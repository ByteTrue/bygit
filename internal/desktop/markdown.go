package desktop

import (
	"fmt"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

func (s *shell) markdownModeControls(c *ui.Context) {
	state := s.controller.MarkdownState()
	if state.Document == nil {
		return
	}
	messages := s.Messages()
	for _, mode := range []struct {
		label string
		mode  app.MarkdownMode
	}{{messages.Text(app.KeySource), app.MarkdownSource}, {messages.Text(app.KeyPreview), app.MarkdownPreview}, {messages.Text(app.KeySplit), app.MarkdownSplit}} {
		if ui.Button(c, mode.label).Clicked() {
			if err := s.controller.SetMarkdownMode(mode.mode); err != nil {
				s.err = fmt.Sprint(err)
			}
		}
	}
}

func (s *shell) documentContent(c *ui.Context) {
	snapshot := s.controller.Snapshot()
	if s.editorPath != snapshot.Document.Path {
		return
	}
	s.syncInlineBlame(snapshot)
	state := s.controller.MarkdownState()
	if state.Document == nil {
		editor.View(c, s.editor).Grow(1).FillWidth().AutoFocus()
		if !s.editorSyncPaused {
			_ = s.controller.EditDocument(s.editor.Buffer.String())
		}
		return
	}
	if !s.editorSyncPaused {
		_ = s.controller.EditMarkdown(s.editor.Buffer.String())
	}
	state = s.controller.MarkdownState()
	switch state.Mode {
	case app.MarkdownPreview:
		s.markdownPreview(c, state)
	case app.MarkdownSplit:
		ui.Row(c).Grow(1).FillWidth().Children(func() {
			editor.View(c, s.editor).Grow(1).FillHeight().AutoFocus()
			s.markdownPreview(c, state)
		})
	default:
		editor.View(c, s.editor).Grow(1).FillWidth().AutoFocus()
	}
}

func (s *shell) markdownPreview(c *ui.Context, state app.MarkdownState) {
	if s.previewPath != state.Path || s.previewAnchor != state.Anchor {
		s.previewAnchorVersion++
	}
	s.previewPath = state.Path
	s.previewAnchor = state.Anchor
	s.markdown.Anchor = state.Anchor
	s.markdown.AnchorVersion = s.previewAnchorVersion
	s.markdown.OnLink = s.openMarkdownLink
	s.markdown.LoadImage = func(destination string) (ui.ImageSource, error) {
		data, err := s.controller.LoadMarkdownImage(destination)
		if err != nil {
			return nil, err
		}
		return ui.DecodeImage(data)
	}
	t := c.Theme()
	ui.Scroll(c).Grow(1).FillWidth().Children(func() {
		ui.Column(c).Grow(1).FillWidth().Padding(18, 24).Gap(8).Children(func() {
			if state.Notice != "" {
				ui.Text(c, state.Notice).TextColor(t.Danger)
			}
			for _, warning := range state.Warnings {
				ui.Text(c, warning.Message+": "+warning.Destination).TextColor(t.Danger)
			}
			markdown.View(c, state.Source, &s.markdown).FillWidth()
		})
	})
}

func (s *shell) openMarkdownLink(destination string) {
	s.run(func() {
		if err := s.controller.OpenMarkdownLink(destination); err != nil && s.controller.MarkdownState().Notice == "" {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}
