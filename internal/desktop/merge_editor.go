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
	document, ok := mergeEditorDocument(state, merge.Path)
	if !ok {
		ui.Text(c, "The Merge Editor result is no longer open.").Padding(12, 12).TextColor(t.TextMuted)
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
			ui.Text(c, "Merge Editor").FontSize(13).Bold()
			ui.Text(c, merge.Path).FontSize(12).TextColor(t.TextMuted).Grow(1)
			unresolved := fmt.Sprintf("%d unresolved", merge.Unresolved)
			if merge.Unresolved == 0 && !merge.HasMarkers {
				unresolved = "No conflict markers"
			}
			if merge.HasMarkers && merge.Unresolved == 0 {
				unresolved = "Unresolved markers remain"
			}
			ui.Text(c, unresolved).FontSize(11).TextColor(t.TextMuted)
			if ui.Button(c, "Save Result").Disabled(!dirty || s.mergeEditorRunning).Clicked() {
				s.saveMergeEditor()
			}
			if ui.Button(c, "Discard Result").Disabled(s.mergeEditorRunning).Clicked() {
				s.discardMergeEditor()
			}
			if ui.Button(c, "Cancel").Disabled(s.mergeEditorRunning).Clicked() {
				s.cancelMergeEditor()
			}
			label := "Mark Resolved"
			if state.Merge.InProgress {
				label = "Complete Merge"
			}
			if ui.Button(c, label).Disabled(merge.Unresolved > 0 || merge.HasMarkers || s.mergeEditorRunning).Clicked() {
				s.completeMergeEditor()
			}
		})

		ui.Row(c).Grow(1).FillWidth().Gap(8).Children(func() {
			baseLabel := "Base (common ancestor)"
			if merge.BaseMissing {
				baseLabel += " — not present"
			}
			mergeVersionPane(c, baseLabel, s.mergeBase, false, "No common base version.")
			mergeVersionPane(c, "Current (ours)", s.mergeCurrent, merge.CurrentDeleted, "Deleted in this version.")
			mergeVersionPane(c, "Incoming (theirs)", s.mergeIncoming, merge.IncomingDeleted, "Deleted in this version.")
		})

		ui.Row(c).Grow(1).FillWidth().Gap(8).Children(func() {
			ui.Column(c).Grow(1).FillHeight().Children(func() {
				ui.Text(c, "Result — editable").FontSize(11).Bold().Padding(0, 2)
				editor.View(c, s.mergeResult).Grow(1).FillWidth()
			})
			ui.Scroll(c).Width(310).Grow(1).FillHeight().Children(func() {
				ui.Column(c).Gap(6).Children(func() {
					ui.Text(c, "Conflicts").FontSize(11).Bold()
					if merge.CurrentDeleted || merge.IncomingDeleted {
						ui.Text(c, "One version deleted this file. Resolve the deletion explicitly; completing an empty result is refused.").FontSize(11).TextColor(t.TextMuted)
						if merge.CurrentDeleted && ui.Button(c, "Resolve as Deleted (current)").Disabled(s.mergeEditorRunning).Clicked() {
							s.resolveMergeDeletion(app.MergeAcceptCurrent)
						}
						if merge.IncomingDeleted && ui.Button(c, "Resolve as Deleted (incoming)").Disabled(s.mergeEditorRunning).Clicked() {
							s.resolveMergeDeletion(app.MergeAcceptIncoming)
						}
						if !merge.CurrentDeleted && ui.Button(c, "Keep Current Version").Disabled(s.mergeEditorRunning).Clicked() {
							s.acceptMergeFile(app.MergeAcceptCurrent)
						}
						if !merge.IncomingDeleted && ui.Button(c, "Keep Incoming Version").Disabled(s.mergeEditorRunning).Clicked() {
							s.acceptMergeFile(app.MergeAcceptIncoming)
						}
					}
					if len(merge.Conflicts) == 0 && !merge.CurrentDeleted && !merge.IncomingDeleted {
						ui.Text(c, "No marker-delimited regions remain. Review the Result, then save or complete.").FontSize(11).TextColor(t.TextMuted)
					}
					for _, conflict := range merge.Conflicts {
						conflict := conflict
						ui.Text(c, fmt.Sprintf("#%d · lines %d–%d", conflict.Index+1, conflict.StartLine, conflict.EndLine)).FontSize(11).Bold()
						ui.Row(c).Gap(4).Children(func() {
							if ui.Button(c, fmt.Sprintf("Accept Current #%d", conflict.Index+1)).Clicked() {
								s.acceptMergeRegion(conflict.Index, app.MergeAcceptCurrent)
							}
							if ui.Button(c, fmt.Sprintf("Accept Incoming #%d", conflict.Index+1)).Clicked() {
								s.acceptMergeRegion(conflict.Index, app.MergeAcceptIncoming)
							}
						})
						ui.Row(c).Gap(4).Children(func() {
							if ui.Button(c, fmt.Sprintf("Accept Both #%d", conflict.Index+1)).Clicked() {
								s.acceptMergeRegion(conflict.Index, app.MergeAcceptBoth)
							}
							if conflict.HasBase && ui.Button(c, fmt.Sprintf("Accept Base #%d", conflict.Index+1)).Clicked() {
								s.acceptMergeRegion(conflict.Index, app.MergeAcceptBase)
							}
						})
					}
				})
			})
		})
		if s.mergeEditorRunning {
			ui.Text(c, "Updating Git conflict state…").FontSize(11).TextColor(t.TextMuted)
		}
	})
}

func mergeVersionPane(c *ui.Context, label string, state *editor.State, deleted bool, absentText string) {
	if deleted {
		label += " — deleted"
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
