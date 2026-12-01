package desktop

import (
	"fmt"
	"strconv"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (s *shell) blameView(c *ui.Context, blame *app.BlameView) {
	messages := s.Messages()
	ui.Row(c).Height(46).Padding(6, 12).Children(func() {
		ui.Text(c, fmt.Sprintf(messages.Text(app.KeyBlamePath), blame.Path)).Grow(1)
	})
	if len(blame.Lines) == 0 {
		ui.Text(c, messages.Text(app.KeyNoLinesToBlame)).Padding(12, 12)
		return
	}
	ui.Scroll(c).Grow(1).FillWidth().Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			for index, line := range blame.Lines {
				index, line := index, line
				attribution := line.Author + " · " + line.Summary
				if line.NotCommitted {
					attribution = messages.Text(app.KeyWorkingTreeNotCommitted)
					if line.PreviousCommit != "" {
						attribution = fmt.Sprintf(messages.Text(app.KeyWorkingTreeBasedOn), shortRevision(line.PreviousCommit))
					}
				}
				ui.Row(c).Gap(5).Children(func() {
					ui.Text(c, strconv.Itoa(line.Line)+"  "+line.Text).FontSize(11).Grow(1)
					ui.Text(c, attribution).FontSize(10)
					if !line.NotCommitted {
						if ui.Button(c.Key("blame-line-"+strconv.Itoa(index)), fmt.Sprintf(messages.Text(app.KeyBlameDiff), shortRevision(line.Commit))).Clicked() {
							s.openBlameLine(index)
						}
					} else if line.PreviousCommit != "" {
						if ui.Button(c.Key("blame-base-"+strconv.Itoa(index)), fmt.Sprintf(messages.Text(app.KeyBaseDiff), shortRevision(line.PreviousCommit))).Clicked() {
							s.openBlameLine(index)
						}
					}
				})
			}
		})
	})
}

func (s *shell) multiDiffView(c *ui.Context, state app.State) {
	messages := state.Messages
	ui.Row(c).Height(46).Padding(6, 12).Children(func() {
		ui.Text(c, fmt.Sprintf(messages.Text(app.KeyMultiDiff), len(state.MultiDiff.Files))).Grow(1)
	})
	if len(state.MultiDiff.Files) == 0 {
		ui.Text(c, messages.Text(app.KeyNoChanges)).Padding(12, 12)
		return
	}
	ui.Scroll(c).Grow(1).FillWidth().Children(func() {
		ui.Column(c).Gap(8).Children(func() {
			for _, file := range state.MultiDiff.Files {
				file := file
				ui.Column(c).Height(320).FillWidth().Children(func() {
					ui.Row(c).Height(38).Padding(4, 8).Children(func() {
						ui.Text(c, file.Change.Path).Grow(1)
						if ui.Button(c.Key("open-multi-"+file.Change.Path), fmt.Sprintf(messages.Text(app.KeyOpenPath), file.Change.Path)).Clicked() {
							s.controller.SelectChange(file.Change)
						}
					})
					s.readOnlyDiff(c, state.Project.Root, file.Diff, "multi")
				})
			}
		})
	})
}

func (s *shell) commitDiffView(c *ui.Context, state app.State) {
	messages := state.Messages
	ui.Row(c).Height(46).Padding(6, 12).Children(func() {
		diff := state.CommitDiff
		title := fmt.Sprintf(messages.Text(app.KeyCommitDiff), shortRevision(diff.Commit))
		if diff.MergeBase {
			title = fmt.Sprintf(messages.Text(app.KeyCompareWithMergeBase), shortRevision(diff.Commit), diff.BaseLabel, shortRevision(diff.Base))
		} else if diff.BaseLabel != "" {
			title = fmt.Sprintf(messages.Text(app.KeyCompareWithBase), shortRevision(diff.Commit), diff.BaseLabel, shortRevision(diff.Base))
		}
		ui.Text(c, title).Grow(1)
		if ui.Button(c.Key("commit-diff-split"), messages.Text(app.KeySplit)).Clicked() {
			s.controller.SetCommitDiffLayout(app.Split)
		}
		if ui.Button(c.Key("commit-diff-inline"), messages.Text(app.KeyInline)).Clicked() {
			s.controller.SetCommitDiffLayout(app.Inline)
		}
	})
	if len(state.CommitDiff.Files) == 0 {
		ui.Text(c, messages.Text(app.KeyNoChangesForPath)).Padding(12, 12)
		return
	}
	ui.Scroll(c).Grow(1).FillWidth().Children(func() {
		ui.Column(c).Gap(8).Children(func() {
			for _, file := range state.CommitDiff.Files {
				file := file
				ui.Column(c).Height(360).FillWidth().Children(func() {
					title := file.Path
					if file.OldPath != "" && file.OldPath != file.Path {
						title = file.OldPath + " → " + file.Path
					}
					ui.Text(c, fmt.Sprintf("%s · %s", title, statusName(file.Status, messages))).Height(32).Padding(6, 8)
					scope := "commit:" + state.CommitDiff.Commit
					if state.CommitDiff.BaseLabel != "" {
						scope = "compare:" + state.CommitDiff.BaseLabel + ":" + state.CommitDiff.Commit
					}
					s.readOnlyDiff(c, state.Project.Root, file.Diff, scope)
				})
			}
		})
	})
}

func statusName(status app.ChangeStatus, messages app.Messages) string {
	switch status {
	case app.Added:
		return messages.Text(app.KeyStatusAdded)
	case app.Modified:
		return messages.Text(app.KeyStatusModified)
	case app.Deleted:
		return messages.Text(app.KeyStatusDeleted)
	case app.Renamed:
		return messages.Text(app.KeyStatusRenamed)
	case app.Copied:
		return messages.Text(app.KeyStatusCopied)
	case app.TypeChanged:
		return messages.Text(app.KeyStatusTypeChanged)
	case app.Conflict:
		return messages.Text(app.KeyStatusConflict)
	default:
		return messages.Text(app.KeyStatusChanged)
	}
}

func submoduleStateName(state app.SubmoduleState, messages app.Messages) string {
	switch state {
	case app.SubmoduleClean:
		return messages.Text(app.KeySubmoduleStateClean)
	case app.SubmoduleModified:
		return messages.Text(app.KeySubmoduleStateModified)
	case app.SubmoduleConflicted:
		return messages.Text(app.KeySubmoduleStateConflicted)
	case app.SubmoduleUninitialized:
		return messages.Text(app.KeySubmoduleStateNotInitialized)
	case app.SubmoduleMissing:
		return messages.Text(app.KeySubmoduleStateMissing)
	case app.SubmoduleBroken:
		return messages.Text(app.KeySubmoduleStateBroken)
	default:
		return ""
	}
}

func (s *shell) readOnlyDiff(c *ui.Context, root string, diff *app.DiffView, scope string) {
	if diff.Binary {
		ui.Text(c, s.Messages().Text(app.KeyBinaryNoTextDiff)).Padding(12, 12)
		return
	}
	s.syncDiff(root, diff, scope)
	s.announceDiffChange(c, diff)
	if s.diff != nil {
		editor.DiffView(c, s.diff).Grow(1).FillWidth()
	}
}
