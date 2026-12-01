package desktop

import (
	"fmt"
	"strconv"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (s *shell) blameView(c *ui.Context, blame *app.BlameView) {
	ui.Row(c).Height(46).Padding(6, 12).Children(func() {
		ui.Text(c, "Blame "+blame.Path).Grow(1)
	})
	if len(blame.Lines) == 0 {
		ui.Text(c, "No lines to blame").Padding(12, 12)
		return
	}
	ui.Scroll(c).Grow(1).FillWidth().Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			for index, line := range blame.Lines {
				index, line := index, line
				attribution := line.Author + " · " + line.Summary
				if line.NotCommitted {
					attribution = "Working tree · not committed"
					if line.PreviousCommit != "" {
						attribution = "Working tree · based on " + shortRevision(line.PreviousCommit)
					}
				}
				ui.Row(c).Gap(5).Children(func() {
					ui.Text(c, strconv.Itoa(line.Line)+"  "+line.Text).FontSize(11).Grow(1)
					ui.Text(c, attribution).FontSize(10)
					if !line.NotCommitted {
						if ui.Button(c.Key("blame-line-"+strconv.Itoa(index)), "Blame diff "+shortRevision(line.Commit)).Clicked() {
							s.openBlameLine(index)
						}
					} else if line.PreviousCommit != "" {
						if ui.Button(c.Key("blame-base-"+strconv.Itoa(index)), "Base diff "+shortRevision(line.PreviousCommit)).Clicked() {
							s.openBlameLine(index)
						}
					}
				})
			}
		})
	})
}

func (s *shell) multiDiffView(c *ui.Context, state app.State) {
	ui.Row(c).Height(46).Padding(6, 12).Children(func() {
		ui.Text(c, fmt.Sprintf("Multi-Diff · %d files", len(state.MultiDiff.Files))).Grow(1)
	})
	if len(state.MultiDiff.Files) == 0 {
		ui.Text(c, "No changes").Padding(12, 12)
		return
	}
	ui.Scroll(c).Grow(1).FillWidth().Children(func() {
		ui.Column(c).Gap(8).Children(func() {
			for _, file := range state.MultiDiff.Files {
				file := file
				ui.Column(c).Height(320).FillWidth().Children(func() {
					ui.Row(c).Height(38).Padding(4, 8).Children(func() {
						ui.Text(c, file.Change.Path).Grow(1)
						if ui.Button(c.Key("open-multi-"+file.Change.Path), "Open "+file.Change.Path).Clicked() {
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
	ui.Row(c).Height(46).Padding(6, 12).Children(func() {
		diff := state.CommitDiff
		title := "Commit diff " + shortRevision(diff.Commit) + " · first-parent comparison"
		if diff.MergeBase {
			title = "Compare " + shortRevision(diff.Commit) + " with merge base of " + diff.BaseLabel + " · base " + shortRevision(diff.Base)
		} else if diff.BaseLabel != "" {
			title = "Compare " + shortRevision(diff.Commit) + " with " + diff.BaseLabel + " · base " + shortRevision(diff.Base)
		}
		ui.Text(c, title).Grow(1)
		if ui.Button(c.Key("commit-diff-split"), "Split").Clicked() {
			s.controller.SetCommitDiffLayout(app.Split)
		}
		if ui.Button(c.Key("commit-diff-inline"), "Inline").Clicked() {
			s.controller.SetCommitDiffLayout(app.Inline)
		}
	})
	if len(state.CommitDiff.Files) == 0 {
		ui.Text(c, "No changes for this path").Padding(12, 12)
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
					ui.Text(c, fmt.Sprintf("%s · %s", title, statusName(file.Status))).Height(32).Padding(6, 8)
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

func statusName(status app.ChangeStatus) string {
	switch status {
	case app.Added:
		return "added"
	case app.Modified:
		return "modified"
	case app.Deleted:
		return "deleted"
	case app.Renamed:
		return "renamed"
	case app.Copied:
		return "copied"
	case app.TypeChanged:
		return "type changed"
	case app.Conflict:
		return "conflict"
	default:
		return "changed"
	}
}

func (s *shell) readOnlyDiff(c *ui.Context, root string, diff *app.DiffView, scope string) {
	if diff.Binary {
		ui.Text(c, "Binary file; no text diff is available.").Padding(12, 12)
		return
	}
	s.syncDiff(root, diff, scope)
	s.announceDiffChange(c, diff)
	if s.diff != nil {
		view := editor.DiffView(c, s.diff).Grow(1).FillWidth()
		s.reportDiffWidth(view)
	}
}
