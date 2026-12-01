package desktop

import (
	"fmt"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (s *shell) sourceControl(c *ui.Context, state app.State) {
	t := c.Theme()
	ui.Column(c).Width(290).FillHeight().Padding(10, 8).Gap(8).Background(t.Surface).Children(func() {
		ui.Row(c).Children(func() {
			ui.Text(c, "Source Control").FontSize(12).Bold().Grow(1)
			if ui.Button(c, "Refresh").Clicked() {
				s.controller.RefreshSourceControl()
			}
		})
		ui.Text(c, state.Project.Name).FontSize(12).TextColor(t.TextMuted)
		if state.Loading {
			ui.Text(c, "Reading Git status…").TextColor(t.TextMuted)
		}
		if !state.Loading && !state.IsRepository {
			ui.Text(c, "This Project is not a Git repository.").TextColor(t.TextMuted)
		}
		if state.IsRepository && !state.Loading && len(state.Changes) == 0 {
			ui.Text(c, "No changes").TextColor(t.TextMuted)
		}
		ui.Column(c).Grow(1).FillWidth().Children(func() {
			lastArea := app.ChangeArea(255)
			for _, change := range state.Changes {
				if change.Area != lastArea {
					ui.Text(c, areaName(change.Area)).FontSize(11).Bold().Padding(4, 2)
					lastArea = change.Area
				}
				change := change
				if ui.Button(c, change.Path).FillWidth().Clicked() {
					s.controller.SelectChange(change)
				}
			}
		})
	})
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		if state.Selected == nil {
			ui.Column(c).Grow(1).Center().Children(func() {
				ui.Text(c, "Select a change to review").FontSize(16)
			})
			return
		}
		ui.Row(c).Height(46).Padding(6, 12).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, state.Selected.Path).Grow(1)
			if state.Diff == nil {
				return
			}
			if ui.Button(c, "Split").Disabled(state.Diff.Layout == app.Split).Clicked() {
				s.controller.SetDiffLayout(app.Split)
			}
			if ui.Button(c, "Inline").Disabled(state.Diff.Layout == app.Inline).Clicked() {
				s.controller.SetDiffLayout(app.Inline)
			}
			if ui.Button(c, "Ignore whitespace").Clicked() {
				s.controller.ToggleIgnoreWhitespace()
			}
			if ui.Button(c, "Expand context").Disabled(state.Diff.ContextLines > 3).Clicked() {
				s.controller.ExpandDiffContext()
			}
		})
		if state.DiffLoading {
			ui.Text(c, "Loading diff…").Padding(12, 12).TextColor(t.TextMuted)
			s.diff = nil
			s.diffKey = ""
			return
		}
		if state.Diff == nil {
			return
		}
		if state.Diff.Binary {
			ui.Text(c, "Binary file; no text diff is available.").Padding(12, 12)
			return
		}
		if len(state.Diff.Hunks) == 0 {
			ui.Text(c, "No text changes with the current options.").Padding(12, 12).TextColor(t.TextMuted)
			return
		}
		s.syncDiff(state.Diff)
		if s.diff != nil {
			editor.DiffView(c, s.diff).Grow(1).FillWidth()
		}
	})
}

func areaName(area app.ChangeArea) string {
	switch area {
	case app.WorkingTree:
		return "Working Tree"
	case app.Staged:
		return "Staged"
	case app.Untracked:
		return "Untracked"
	case app.Conflicts:
		return "Conflicts"
	default:
		return "Changes"
	}
}

func (s *shell) syncDiff(diff *app.DiffView) {
	key := fmt.Sprintf("%s\x00%d\x00%t\x00%d", diff.Path, diff.Area, diff.IgnoreWhitespace, diff.ContextLines)
	layout := editor.DiffSplit
	if diff.Layout == app.Inline {
		layout = editor.DiffUnified
	}
	if s.diff != nil && s.diffKey == key {
		s.diff.Layout = layout
		return
	}
	patch := editor.FilePatch{OldName: diff.OldPath, NewName: diff.Path, Binary: diff.Binary}
	if patch.OldName == "" {
		patch.OldName = diff.Path
	}
	for _, hunk := range diff.Hunks {
		converted := editor.PatchHunk{
			OldStart: hunk.OldStart, OldLines: hunk.OldLines,
			NewStart: hunk.NewStart, NewLines: hunk.NewLines, Section: hunk.Section,
		}
		for _, line := range hunk.Lines {
			prefix := byte(' ')
			switch line.Kind {
			case app.DeletedLine:
				prefix = '-'
			case app.AddedLine:
				prefix = '+'
			}
			converted.Lines = append(converted.Lines, string(prefix)+line.Text)
			if line.NoNewline {
				converted.Lines = append(converted.Lines, `\ No newline at end of file`)
			}
		}
		patch.Hunks = append(patch.Hunks, converted)
	}
	state := &editor.DiffState{Inline: editor.DiffInlineChar, ExpandUnchanged: diff.ContextLines > 3}
	state.SetPatch(patch)
	state.Layout = layout
	s.diff = state
	s.diffKey = key
}
