package desktop

import (
	"context"
	"fmt"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (s *shell) openMergeEditor(change app.Change) {
	s.mergeEditorPath = ""
	s.mergeEditorText = ""
	if err := s.controller.OpenMergeEditor(context.Background(), change); err != nil {
		s.setError(err)
	}
}

func (s *shell) mergeEditorPanel(c *ui.Context, state app.State) {
	t := c.Theme()
	merge := state.MergeEditor
	messages := state.Messages
	document, ok := mergeEditorDocument(state, merge.Path)
	if !ok {
		ui.Text(c, messages.Text(app.KeyMergeEditorResultClosed)).Padding(12, 12).TextColor(t.TextMuted)
		return
	}
	if s.mergeEditorPath != merge.Path {
		s.mergeEditorPath = merge.Path
		s.mergeBase = mergeReadOnly(merge.BaseText, merge.Path)
		s.mergeCurrent = mergeReadOnly(merge.CurrentText, merge.Path)
		s.mergeIncoming = mergeReadOnly(merge.IncomingText, merge.Path)
		s.mergeResult = mergeEditable(document.Text, merge.Path)
		s.mergeEditorText = document.Text
	}
	dirty := s.syncMergeEditorResult(document)

	ui.Column(c).Grow(1).FillWidth().Padding(8, 10).Gap(8).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, messages.Text(app.KeyMergeEditor)).FontSize(13).Bold()
			ui.Text(c, merge.Path).FontSize(12).TextColor(t.TextMuted).Grow(1)
			unresolved := fmt.Sprintf(messages.Text(app.KeyMergeUnresolved), merge.Unresolved)
			if merge.Unresolved == 0 && !merge.HasMarkers {
				unresolved = messages.Text(app.KeyNoConflictMarkers)
			}
			if merge.HasMarkers && merge.Unresolved == 0 {
				unresolved = messages.Text(app.KeyUnresolvedMarkersRemain)
			}
			ui.Text(c, unresolved).FontSize(11).TextColor(t.TextMuted)
			if ui.Button(c, messages.Text(app.KeySaveResult)).Disabled(!dirty || s.mergeEditorRunning).Clicked() {
				s.saveMergeEditor()
			}
			if ui.Button(c, messages.Text(app.KeyDiscardResult)).Disabled(s.mergeEditorRunning).Clicked() {
				s.discardMergeEditor()
			}
			if ui.Button(c, messages.Text(app.KeyCancel)).Disabled(s.mergeEditorRunning).Clicked() {
				s.cancelMergeEditor()
			}
			if ui.Button(c, messages.Text(app.KeyMarkResolved)).Disabled(merge.Unresolved > 0 || merge.HasMarkers || s.mergeEditorRunning).Clicked() {
				s.completeMergeEditor()
			}
		})

		ui.Row(c).Grow(1).FillWidth().Gap(8).Children(func() {
			baseLabel := messages.Text(app.KeyBaseCommonAncestor)
			if merge.BaseMissing {
				baseLabel += messages.Text(app.KeyNotPresentSuffix)
			}
			mergeVersionPane(c, baseLabel, s.mergeBase, false, messages.Text(app.KeyNoCommonBase), messages)
			mergeVersionPane(c, messages.Text(app.KeyCurrentOurs), s.mergeCurrent, merge.CurrentDeleted, messages.Text(app.KeyDeletedInVersion), messages)
			mergeVersionPane(c, messages.Text(app.KeyIncomingTheirs), s.mergeIncoming, merge.IncomingDeleted, messages.Text(app.KeyDeletedInVersion), messages)
		})

		ui.Row(c).Grow(1).FillWidth().Gap(8).Children(func() {
			ui.Column(c).Grow(1).FillHeight().Children(func() {
				ui.Text(c, messages.Text(app.KeyResultEditable)).FontSize(11).Bold().Padding(0, 2)
				editor.View(c, s.mergeResult).Grow(1).FillWidth()
			})
			ui.Scroll(c).Width(310).Grow(1).FillHeight().Children(func() {
				ui.Column(c).Gap(6).Children(func() {
					ui.Text(c, messages.Text(app.KeyConflicts)).FontSize(11).Bold()
					if merge.CurrentDeleted || merge.IncomingDeleted {
						ui.Text(c, messages.Text(app.KeyDeletionResolutionHint)).FontSize(11).TextColor(t.TextMuted)
						if merge.CurrentDeleted && ui.Button(c, messages.Text(app.KeyResolveDeletedCurrent)).Disabled(s.mergeEditorRunning).Clicked() {
							s.resolveMergeDeletion(app.MergeAcceptCurrent)
						}
						if merge.IncomingDeleted && ui.Button(c, messages.Text(app.KeyResolveDeletedIncoming)).Disabled(s.mergeEditorRunning).Clicked() {
							s.resolveMergeDeletion(app.MergeAcceptIncoming)
						}
						if !merge.CurrentDeleted && ui.Button(c, messages.Text(app.KeyKeepCurrentVersion)).Disabled(s.mergeEditorRunning).Clicked() {
							s.acceptMergeFile(app.MergeAcceptCurrent)
						}
						if !merge.IncomingDeleted && ui.Button(c, messages.Text(app.KeyKeepIncomingVersion)).Disabled(s.mergeEditorRunning).Clicked() {
							s.acceptMergeFile(app.MergeAcceptIncoming)
						}
					}
					if len(merge.Conflicts) == 0 && !merge.CurrentDeleted && !merge.IncomingDeleted {
						ui.Text(c, messages.Text(app.KeyNoMarkerRegions)).FontSize(11).TextColor(t.TextMuted)
					}
					for _, conflict := range merge.Conflicts {
						conflict := conflict
						ui.Text(c, fmt.Sprintf(messages.Text(app.KeyConflictHeader), conflict.Index+1, conflict.StartLine, conflict.EndLine)).FontSize(11).Bold()
						ui.Row(c).Gap(4).Children(func() {
							if ui.Button(c, fmt.Sprintf(messages.Text(app.KeyAcceptCurrent), conflict.Index+1)).Clicked() {
								s.acceptMergeRegion(conflict.Index, app.MergeAcceptCurrent)
							}
							if ui.Button(c, fmt.Sprintf(messages.Text(app.KeyAcceptIncoming), conflict.Index+1)).Clicked() {
								s.acceptMergeRegion(conflict.Index, app.MergeAcceptIncoming)
							}
						})
						ui.Row(c).Gap(4).Children(func() {
							if ui.Button(c, fmt.Sprintf(messages.Text(app.KeyAcceptBoth), conflict.Index+1)).Clicked() {
								s.acceptMergeRegion(conflict.Index, app.MergeAcceptBoth)
							}
							if conflict.HasBase && ui.Button(c, fmt.Sprintf(messages.Text(app.KeyAcceptBase), conflict.Index+1)).Clicked() {
								s.acceptMergeRegion(conflict.Index, app.MergeAcceptBase)
							}
						})
					}
				})
			})
		})
		if s.mergeEditorRunning {
			ui.Text(c, messages.Text(app.KeyUpdatingConflictState)).FontSize(11).TextColor(t.TextMuted)
		}
	})
}

func mergeVersionPane(c *ui.Context, label string, state *editor.State, deleted bool, absentText string, messages app.Messages) {
	if deleted {
		label += messages.Text(app.KeyDeletedSuffix)
	}
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		ui.Text(c, label).FontSize(11).Bold().Padding(0, 2)
		if deleted || state == nil {
			ui.Text(c, absentText).FontSize(11).TextColor(c.Theme().TextMuted).Padding(0, 2)
			return
		}
		editor.View(c, state).Grow(1).FillWidth()
	})
}

func mergeReadOnly(text, path string) *editor.State {
	buffer := editor.NewBuffer(text)
	buffer.SetLanguage(editor.LanguageFor(path))
	return &editor.State{Buffer: buffer, ReadOnly: true, SoftWrap: true}
}

func mergeEditable(text, path string) *editor.State {
	buffer := editor.NewBuffer(text)
	buffer.SetLanguage(editor.LanguageFor(path))
	return &editor.State{Buffer: buffer, SoftWrap: true}
}

func mergeEditorDocument(state app.State, path string) (app.Document, bool) {
	if state.Document.Path == path && state.Document.Area == app.WorkingTree {
		return state.Document, true
	}
	for _, document := range state.Documents {
		if document.Path == path && document.Area == app.WorkingTree {
			return document, true
		}
	}
	return app.Document{}, false
}

func (s *shell) syncMergeEditorResult(document app.Document) bool {
	if s.mergeResult == nil {
		return document.Dirty
	}
	bufferText := s.mergeResult.Buffer.String()
	if bufferText == document.Text {
		s.mergeEditorText = document.Text
		return document.Dirty
	}
	if bufferText == s.mergeEditorText {
		s.mergeResult.Buffer.Reset(document.Text)
		s.mergeEditorText = document.Text
		return document.Dirty
	}
	if err := s.controller.EditMergeResult(bufferText); err != nil {
		s.setError(err)
		return document.Dirty
	}
	s.mergeEditorText = bufferText
	return true
}

func (s *shell) flushMergeEditorResult() {
	if s.mergeResult == nil {
		return
	}
	text := s.mergeResult.Buffer.String()
	if text == s.mergeEditorText {
		return
	}
	if err := s.controller.EditMergeResult(text); err != nil {
		s.setError(err)
		return
	}
	s.mergeEditorText = text
}

func (s *shell) acceptMergeRegion(index int, side app.MergeSide) {
	s.flushMergeEditorResult()
	if err := s.controller.AcceptMergeRegion(index, side); err != nil {
		s.setError(err)
	}
}

func (s *shell) acceptMergeFile(side app.MergeSide) {
	s.flushMergeEditorResult()
	if err := s.controller.AcceptMergeFile(side); err != nil {
		s.setError(err)
	}
}

func (s *shell) resolveMergeDeletion(side app.MergeSide) {
	s.flushMergeEditorResult()
	s.mergeEditorRunning = true
	s.run(func() {
		err := s.controller.ResolveMergeDeletion(context.Background(), side)
		s.update(func() {
			s.mergeEditorRunning = false
			s.mergeEditorPath = ""
			s.mergeEditorText = ""
			if err != nil {
				s.setError(err)
			}
		})
	})
}

func (s *shell) saveMergeEditor() {
	s.flushMergeEditorResult()
	s.mergeEditorRunning = true
	s.run(func() {
		err := s.controller.SaveMergeEditor(context.Background())
		s.update(func() {
			s.mergeEditorRunning = false
			if err != nil {
				s.setError(err)
			}
		})
	})
}

func (s *shell) discardMergeEditor() {
	s.mergeEditorPath = ""
	s.mergeEditorText = ""
	s.mergeEditorRunning = true
	s.run(func() {
		err := s.controller.DiscardMergeEditor(context.Background())
		s.update(func() {
			s.mergeEditorRunning = false
			if err != nil {
				s.setError(err)
			}
		})
	})
}

func (s *shell) cancelMergeEditor() {
	s.flushMergeEditorResult()
	if err := s.controller.CancelMergeEditor(); err != nil {
		s.setError(err)
		return
	}
	s.mergeEditorPath = ""
	s.mergeEditorText = ""
}

func (s *shell) completeMergeEditor() {
	s.flushMergeEditorResult()
	s.mergeEditorRunning = true
	s.run(func() {
		err := s.controller.CompleteMergeEditor(context.Background())
		s.update(func() {
			s.mergeEditorRunning = false
			s.mergeEditorPath = ""
			s.mergeEditorText = ""
			if err != nil {
				s.setError(err)
			}
		})
	})
}
