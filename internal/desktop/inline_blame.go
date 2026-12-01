package desktop

import (
	"context"
	"strings"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// inlineBlameMargin decorates a few lines beyond the viewport so a small scroll
// does not wait for another frame to show attribution.
const inlineBlameMargin = 40

func (s *shell) toggleInlineBlame(path string) {
	if blame := s.controller.Snapshot().InlineBlame; blame != nil && blame.Path == path {
		s.controller.HideInlineBlame()
		return
	}
	s.run(func() {
		if err := s.controller.ShowInlineBlame(context.Background(), path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) compareHistoryCommit(commit string, mergeBase bool) {
	ref := strings.TrimSpace(s.compareRef)
	if commit == "" || ref == "" {
		return
	}
	s.run(func() {
		var err error
		if mergeBase {
			err = s.controller.CompareHistoryCommitWithMergeBase(context.Background(), commit, ref)
		} else {
			err = s.controller.CompareHistoryCommitWithRef(context.Background(), commit, ref)
		}
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

// syncInlineBlame replaces trailing inlays with attribution for the visible
// lines. It runs on the UI thread and only touches the editor's decoration.
func (s *shell) syncInlineBlame(state app.State) {
	if s.editor == nil {
		return
	}
	if state.InlineBlame == nil || state.InlineBlame.Path != state.Document.Path {
		s.editor.SetInlays(nil)
		return
	}
	first, last := s.editor.VisibleLines()
	s.editor.SetInlays(inlineBlameInlays(s.editor.Buffer, state.InlineBlame, first-inlineBlameMargin, last+inlineBlameMargin, state.Messages))
}

// inlineBlameInlays builds trailing attribution for buffers lines first
// through last, from 0. A line is decorated only while its text still matches
// the blame snapshot, so edits hide attribution instead of misattributing it.
func inlineBlameInlays(buffer *editor.Buffer, blame *app.BlameView, first, last int, messages app.Messages) []editor.Inlay {
	if buffer == nil || blame == nil {
		return nil
	}
	count := buffer.LineCount()
	from := max(0, first)
	to := min(count-1, last)
	if to < from {
		return nil
	}
	inlays := make([]editor.Inlay, 0, to-from+1)
	for i := from; i <= to && i < len(blame.Lines); i++ {
		line := strings.TrimSuffix(buffer.Line(i), "\r")
		attribution := blame.Lines[i]
		if attribution.Line != i+1 || attribution.Text != line {
			continue
		}
		text := "  " + attribution.Author + " · " + shortRevision(attribution.Commit)
		if attribution.NotCommitted {
			text = "  " + messages.Text(app.KeyWorkingTreeNotCommitted)
		}
		inlays = append(inlays, editor.Inlay{
			Offset:   buffer.Offset(editor.Pos{Line: i}) + len(line),
			Text:     text,
			Trailing: true,
		})
	}
	return inlays
}

// inlineBlameStatus shows the caret line's attribution and a jump back to the
// Commit Graph. It reads the same snapshot as the decoration and hides itself
// when the caret line has unsaved text that blame has not attributed.
func (s *shell) inlineBlameStatus(c *ui.Context, state app.State) {
	blame := state.InlineBlame
	if blame == nil || s.editor == nil || blame.Path != state.Document.Path {
		return
	}
	pos := s.editor.CursorPos()
	if pos.Line < 0 || pos.Line >= s.editor.Buffer.LineCount() || pos.Line >= len(blame.Lines) {
		return
	}
	line := strings.TrimSuffix(s.editor.Buffer.Line(pos.Line), "\r")
	attribution := blame.Lines[pos.Line]
	messages := state.Messages
	label, commit := messages.Text(app.KeyUncommittedChanges), ""
	switch {
	case attribution.Line != pos.Line+1 || attribution.Text != line:
	case attribution.NotCommitted:
		label, commit = messages.Text(app.KeyWorkingTreeNotCommitted), attribution.PreviousCommit
	default:
		label = attribution.Author + " · " + attribution.Summary + " · " + shortRevision(attribution.Commit)
		commit = attribution.Commit
	}
	t := c.Theme()
	ui.Row(c).Height(26).Padding(2, 12).Gap(8).AlignItems(ui.Center).BorderWidth(1, 0, 0, 0).BorderColor(t.Border).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(t.TextMuted).Grow(1)
		if commit != "" && ui.Button(c.Key("inline-blame-history"), messages.Text(app.KeyBackToHistory)).FontSize(11).Clicked() {
			s.showBlameCommit(commit)
		}
	})
}

func (s *shell) showBlameCommit(commit string) {
	s.run(func() {
		if err := s.controller.ShowCommitInHistory(context.Background(), commit); err != nil {
			s.setError(err)
			return
		}
		if err := s.controller.SetSidebar(app.SidebarSourceControl); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.showSearch = false })
	})
}
