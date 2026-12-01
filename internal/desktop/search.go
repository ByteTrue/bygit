package desktop

import (
	"context"
	"fmt"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func (s *shell) searchPanel(c *ui.Context) {
	t := c.Theme()
	messages := s.Messages()
	ui.Text(c, messages.Text(app.KeyProjectSearch)).FontSize(12).Bold()
	queryInput := ui.TextInput(c.Key("project-search-query"), &s.searchQuery).Label(messages.Text(app.KeySearchQuery)).Placeholder(messages.Text(app.KeySearchInProjectPlaceholder))
	if queryInput.Submitted() {
		s.find()
	}
	ui.TextInput(c.Key("project-replacement"), &s.searchReplacement).Label(messages.Text(app.KeyReplacement)).Placeholder(messages.Text(app.KeyReplacementPlaceholder))
	ui.Row(c).Gap(6).Children(func() {
		if ui.Button(c, messages.Text(app.KeyFind)).Disabled(s.searchQuery == "").Clicked() {
			s.find()
		}
		if ui.Button(c, messages.Text(app.KeyFindInFile)).Disabled(s.searchQuery == "" || s.controller.Snapshot().Document.Path == "").Clicked() {
			s.findInFile()
		}
		if ui.Button(c, messages.Text(app.KeyReplaceNext)).Disabled(s.searchQuery == "" || s.controller.Snapshot().Document.Path == "").Clicked() {
			s.replaceNext()
		}
	})
	if ui.Button(c, messages.Text(app.KeyReplaceAllInFile)).Disabled(s.searchQuery == "" || s.controller.Snapshot().Document.Path == "").Clicked() {
		s.replaceAllInFile()
	}
	if ui.Button(c, messages.Text(app.KeyReplaceAllInProject)).Disabled(s.searchQuery == "").Clicked() {
		s.replaceAllInProject()
	}
	if s.searchStatus != "" {
		ui.Text(c, s.searchStatus).FontSize(12).TextColor(t.TextMuted)
	}
	ui.Scroll(c).Grow(1).FillWidth().Children(func() {
		ui.Column(c).Gap(5).FillWidth().Children(func() {
			for _, file := range s.searchResult.Files {
				ui.Text(c, fmt.Sprintf("%s (%d)", file.Path, len(file.Matches))).Bold()
				for _, match := range file.Matches {
					label := fmt.Sprintf("%s:%d:%d", file.Path, match.Line, match.Column)
					filePath, selected := file.Path, match
					if ui.Button(c, label).Label(label).Clicked() {
						s.openMatch(filePath, selected)
					}
				}
			}
			for _, skipped := range s.searchResult.Skipped {
				ui.Text(c, fmt.Sprintf(messages.Text(app.KeySkipped), skipped.Path, skipped.Reason)).FontSize(11).TextColor(t.TextMuted)
			}
		})
	})
}

func (s *shell) find() {
	messages := s.Messages()
	if s.searchQuery == "" {
		s.searchStatus = messages.Text(app.KeyEnterSearchQuery)
		return
	}
	results, cancel, err := s.controller.SearchProject(s.searchQuery)
	if err != nil {
		s.setError(err)
		return
	}
	if s.searchCancel != nil {
		s.searchCancel()
	}
	s.searchCancel = cancel
	s.searchGeneration++
	generation := s.searchGeneration
	s.searchStatus = messages.Text(app.KeySearching)
	s.searchResult = app.ProjectSearchResult{}
	s.run(func() {
		result := <-results
		s.update(func() {
			if generation != s.searchGeneration || result.Cancelled {
				return
			}
			if result.Err != nil {
				s.err = fmt.Sprint(result.Err)
				s.searchStatus = messages.Text(app.KeySearchFailed)
				return
			}
			s.searchResult = result
			matches := 0
			for _, file := range result.Files {
				matches += len(file.Matches)
			}
			s.searchStatus = fmt.Sprintf(messages.Text(app.KeySearchMatchesFiles), matches, len(result.Files), len(result.Skipped))
		})
	})
}

func (s *shell) findInFile() {
	messages := s.Messages()
	s.flushEditor()
	if s.searchCancel != nil {
		s.searchCancel()
		s.searchCancel = nil
	}
	s.searchGeneration++
	query := s.searchQuery
	s.run(func() {
		matches, err := s.controller.FindText(query)
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			document := s.controller.Snapshot().Document
			s.searchResult = app.ProjectSearchResult{}
			if len(matches) > 0 {
				s.searchResult.Files = []app.ProjectFileSearch{{Path: document.Path, Matches: matches}}
			}
			s.searchStatus = fmt.Sprintf(messages.Text(app.KeySearchMatchesFile), len(matches))
		})
	})
}

func (s *shell) replaceNext() {
	messages := s.Messages()
	s.flushEditor()
	s.editorSyncPaused = true
	query, replacement := s.searchQuery, s.searchReplacement
	s.run(func() {
		replaced, err := s.controller.ReplaceNext(query, replacement)
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			s.refreshEditorFromController()
			if replaced {
				s.searchStatus = messages.Text(app.KeyReplacedNextMatch)
			} else {
				s.searchStatus = messages.Text(app.KeyNoFurtherMatch)
			}
		})
	})
}

func (s *shell) replaceAllInFile() {
	messages := s.Messages()
	s.flushEditor()
	s.editorSyncPaused = true
	query, replacement := s.searchQuery, s.searchReplacement
	s.run(func() {
		count, err := s.controller.ReplaceAll(query, replacement)
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			s.refreshEditorFromController()
			s.searchStatus = fmt.Sprintf(messages.Text(app.KeyReplacedMatchesFile), count)
		})
	})
}

func (s *shell) replaceAllInProject() {
	messages := s.Messages()
	s.flushEditor()
	s.editorSyncPaused = true
	query, replacement := s.searchQuery, s.searchReplacement
	s.run(func() {
		result, err := s.controller.ReplaceProject(query, replacement)
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			s.refreshEditorFromController()
			replacements, unsaved := 0, 0
			for _, file := range result.Files {
				replacements += file.Replacements
				if !file.Saved {
					unsaved++
				}
			}
			s.searchStatus = fmt.Sprintf(messages.Text(app.KeyReplacedMatchesFiles), replacements, len(result.Files), unsaved, len(result.Failed), len(result.Skipped))
			for _, failure := range result.Failed {
				s.err = fmt.Sprintf("%s: %v", failure.Path, failure.Err)
			}
		})
	})
}

func (s *shell) openMatch(path string, match app.Match) {
	s.run(func() {
		if err := s.controller.OpenDocument(context.Background(), path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			state := s.controller.Snapshot()
			s.syncEditor(state.Document, state.Preferences)
			if s.editor != nil {
				s.editor.Select(match.Offset, match.Offset+match.Length)
			}
		})
	})
}

func (s *shell) refreshEditorFromController() {
	s.editorSyncPaused = false
	state := s.controller.Snapshot()
	document := state.Document
	if s.editor != nil && s.editorPath == document.Path && s.editor.Buffer.String() != document.Text {
		s.editor = nil
	}
	s.syncEditor(document, state.Preferences)
}

func (s *shell) resetSearchView() {
	if s.searchCancel != nil {
		s.searchCancel()
		s.searchCancel = nil
	}
	s.searchGeneration++
	s.searchResult = app.ProjectSearchResult{}
	s.searchStatus = ""
	s.searchQuery = ""
	s.searchReplacement = ""
	s.showSearch = false
	s.editorSyncPaused = false
}

func (s *shell) flushEditor() {
	if s.editor != nil {
		_ = s.controller.EditDocument(s.editor.Buffer.String())
	}
}
