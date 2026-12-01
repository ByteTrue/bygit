package desktop

import (
	"context"
	"fmt"

	"bygit/internal/app"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

type shell struct {
	controller           *app.Controller
	window               *mygo.Window
	run                  func(func())
	update               func(func())
	pickProject          func() ([]string, error)
	editor               *editor.State
	editorPath           string
	editorSyncPaused     bool
	expanded             map[string]bool
	projectPath          string
	cloneSource          string
	cloneDestination     string
	err                  string
	previewPath          string
	previewAnchor        string
	previewAnchorVersion uint64
	markdown             markdown.Options
	diff                 *editor.DiffState
	diffKey              string
	diagnostics          bool
	page                 app.CommandEffect
	query                string
	showSearch           bool
	searchQuery          string
	searchReplacement    string
	searchResult         app.ProjectSearchResult
	searchStatus         string
	searchCancel         func()
	searchGeneration     uint64
	fontSize             string
	lineHeight           string
	problem              string
}

func newShell(controller *app.Controller) *shell {
	s := &shell{
		controller: controller,
		run:        func(fn func()) { go fn() },
		update:     func(fn func()) { fn() },
		expanded:   make(map[string]bool),
	}
	s.pickProject = func() ([]string, error) {
		return mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: s.window, Directory: true, Title: "Open Project"})
	}
	return s
}

func NewShell(controller *app.Controller) *shell {
	return newShell(controller)
}

func (s *shell) View(c *ui.Context) {
	s.view(c)
}

func (s *shell) AttachWindow(window *mygo.Window) {
	s.window = window
	s.update = window.Update
	go func() {
		for range s.controller.Updates() {
			window.Update(func() {})
		}
	}()
}

func (s *shell) ChooseProject() {
	s.chooseProject()
}

func (s *shell) OpenProject(path string) {
	s.openProject(path)
}

func (s *shell) Save() {
	s.save()
}

func (s *shell) ShowSearch() {
	s.controller.ShowExplorer()
	s.showSearch = true
}

func (s *shell) view(c *ui.Context) {
	c.OnShortcut(ui.Cmd, ui.KeyO, s.chooseProject)
	c.OnShortcut(ui.Cmd, ui.KeyS, s.save)
	c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyF, func() { s.ShowSearch() })
	c.OnShortcut(ui.Cmd, ui.KeyComma, func() { s.execute(app.CommandPreferences) })
	openCommands := func() { s.execute(app.CommandShowAll) }
	c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyP, openCommands)
	c.OnShortcut(ui.Cmd, ui.KeyK, openCommands)
	c.OnShortcut(0, ui.KeyEscape, func() { s.page = "" })
	state := s.controller.Snapshot()
	if s.page != "" {
		ui.Column(c).Padding(24).Fill().Children(func() {
			switch s.page {
			case app.OpenPreferences:
				s.preferencesView(c, state)
			case app.ShowAllCommands:
				s.commandsView(c, state)
			}
		})
		return
	}
	if state.Project.Root == "" {
		s.welcome(c, state.Messages)
		return
	}
	s.syncEditor(state.Document, state.Preferences)
	t := c.Theme()
	ui.Column(c).Fill().Children(func() {
		s.commandButtons(c, state.Messages)
		if s.err != "" {
			ui.Row(c).Padding(6, 12).Gap(12).Background(t.Surface).Children(func() {
				ui.Text(c, s.err).Grow(1).TextColor(t.Danger)
				if ui.Button(c, state.Messages.Close).Clicked() {
					s.err = ""
				}
			})
		}
		if state.Notification != nil {
			ui.Row(c).Padding(6, 12).Gap(12).Background(t.Surface).Children(func() {
				ui.Text(c, state.Notification.Summary).Grow(1).TextColor(t.Danger)
				if ui.Button(c, "Diagnostics").Clicked() {
					s.diagnostics = !s.diagnostics
				}
			})
			if s.diagnostics {
				ui.Text(c, state.Notification.Detail).Padding(6, 12).FontSize(11)
			}
		}
		ui.Row(c).Grow(1).FillWidth().Children(func() {
			ui.Column(c).Width(54).FillHeight().PaddingY(10).AlignItems(ui.Center).Background(t.Surface).Children(func() {
				if ui.Button(c, "Files").Label(state.Messages.Explorer).FontSize(11).Clicked() {
					s.showSearch = false
					s.controller.ShowExplorer()
				}
				if ui.Button(c, "Search").Label("Search").FontSize(11).Clicked() {
					s.ShowSearch()
				}
				if ui.Button(c, "Source Control").FontSize(11).Clicked() {
					s.showSearch = false
					s.controller.ShowSourceControl()
					s.controller.RefreshSourceControl()
				}
			})
			if state.Sidebar == app.SidebarSourceControl && !s.showSearch {
				s.sourceControl(c, state)
				return
			}
			ui.Column(c).Width(310).FillHeight().Padding(10, 8).Gap(8).Background(t.Surface).Children(func() {
				if s.showSearch {
					s.searchPanel(c)
				} else {
					ui.Text(c, state.Messages.Explorer).FontSize(12).Bold()
				}
				ui.Text(c, state.Project.Name).FontSize(13).TextColor(t.TextMuted)
				if !s.showSearch {
					ui.Tree(c, func() {
						for _, entry := range state.Entries {
							s.entry(c, entry, state.Document.Path)
						}
					}).Grow(1).FillWidth()
				}
			})
			ui.Column(c).Grow(1).FillHeight().Children(func() {
				s.documentHeader(c, state.Document, state.Messages)
				if s.editor != nil {
					s.documentContent(c)
				} else {
					ui.Column(c).Grow(1).Center().Children(func() {
						ui.Text(c, state.Messages.SelectFile).FontSize(16)
						ui.Text(c, state.Messages.FileOpenHint).TextColor(t.TextMuted)
					})
				}
			})
		})
	})
}

func (s *shell) welcome(c *ui.Context, messages app.Messages) {
	t := c.Theme()
	ui.Column(c).Fill().Center().Gap(12).Children(func() {
		ui.Text(c, "bygit").FontSize(30).Bold()
		ui.Text(c, messages.Welcome).TextColor(t.TextMuted)
		if ui.PrimaryButton(c, messages.OpenProject).Clicked() {
			s.chooseProject()
		}
		ui.TextInput(c.Key("project-path"), &s.projectPath).Label("Project folder").Placeholder("/path/to/project").Width(420)
		if ui.Button(c, "Initialize Git").Disabled(s.projectPath == "").Clicked() {
			s.initializeProject(s.projectPath)
		}
		ui.Text(c, "Clone a repository").Bold()
		ui.TextInput(c.Key("clone-source"), &s.cloneSource).Label("Clone source").Placeholder("Repository URL or local path").Width(420)
		ui.TextInput(c.Key("clone-destination"), &s.cloneDestination).Label("Clone destination").Placeholder("/path/to/new-project").Width(420)
		if ui.Button(c, "Clone and Open").Disabled(s.cloneSource == "" || s.cloneDestination == "").Clicked() {
			s.cloneProject(s.cloneSource, s.cloneDestination)
		}
		s.commandButtons(c, messages)
		if s.err != "" {
			ui.Text(c, s.err).TextColor(t.Danger)
		}
	})
}

func (s *shell) entry(c *ui.Context, entry app.Entry, selected string) {
	var open *bool
	if entry.Directory {
		value := s.expanded[entry.Path]
		open = &value
		defer func() { s.expanded[entry.Path] = value }()
	}
	item := ui.TreeItem(c, entry.Name, open, func() {
		for _, child := range entry.Children {
			s.entry(c, child, selected)
		}
	}).Selected(entry.Path == selected)
	if item.Clicked() && !entry.Directory {
		s.openDocument(entry.Path)
	}
}

func (s *shell) documentHeader(c *ui.Context, document app.Document, messages app.Messages) {
	t := c.Theme()
	ui.Row(c).Height(46).Padding(6, 12).Gap(10).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		name := messages.NoFileSelected
		if document.Path != "" {
			name = document.Name
			if document.Dirty {
				name += " •"
			}
		}
		ui.Text(c, name).Grow(1)
		ui.Text(c, document.Path).FontSize(12).TextColor(t.TextMuted)
		s.markdownModeControls(c)
		if ui.Button(c, messages.Save).Disabled(document.Path == "" || !document.Dirty).Clicked() {
			s.save()
		}
	})
}

func (s *shell) syncEditor(document app.Document, preferences app.Preferences) {
	if document.Path == "" {
		s.editor = nil
		s.editorPath = ""
		return
	}
	if s.editor != nil && s.editorPath == document.Path {
		s.editor.Font.Size = float32(preferences.EditorFontSize)
		s.editor.LineHeight = float32(preferences.EditorLineHeight)
		return
	}
	buffer := editor.NewBuffer(document.Text)
	buffer.SetLanguage(editor.LanguageFor(document.Path))
	s.editor = &editor.State{
		Buffer: buffer, SoftWrap: true,
		Font:       ui.Font{Size: float32(preferences.EditorFontSize)},
		LineHeight: float32(preferences.EditorLineHeight),
	}
	if !document.Dirty {
		buffer.MarkSaved()
	}
	s.editorPath = document.Path
}

func (s *shell) chooseProject() {
	s.run(func() {
		paths, err := s.pickProject()
		if err != nil {
			s.setError(err)
			return
		}
		if len(paths) == 0 {
			return
		}
		if err := s.controller.OpenProject(context.Background(), paths[0]); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.resetSearchView() })
	})
}

func (s *shell) openProject(path string) {
	s.run(func() {
		if err := s.controller.OpenProject(context.Background(), path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.resetSearchView() })
	})
}

func (s *shell) initializeProject(path string) {
	s.run(func() {
		if err := s.controller.InitializeProject(context.Background(), path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) cloneProject(source, destination string) {
	s.run(func() {
		if err := s.controller.CloneProject(context.Background(), source, destination); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) openDocument(path string) {
	s.run(func() {
		if err := s.controller.OpenDocument(context.Background(), path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) save() {
	if s.editor == nil {
		return
	}
	s.flushEditor()
	s.run(func() {
		if err := s.controller.SaveDocument(context.Background()); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			if s.editor != nil && !s.controller.Snapshot().Document.Dirty {
				s.editor.Buffer.MarkSaved()
			}
		})
	})
}

func (s *shell) setError(err error) {
	s.update(func() { s.err = fmt.Sprint(err) })
}
