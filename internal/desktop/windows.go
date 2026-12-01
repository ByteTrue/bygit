package desktop

import (
	"errors"
	"runtime"
	"sync"

	"bygit/internal/app"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// WindowHost is the native window behavior the desktop shell needs. A
// *mygo.Window satisfies it; tests provide an in-memory host.
type WindowHost interface {
	Update(func())
	SetMenu(*mygo.Menu)
	OnClose(func(*mygo.CloseEvent)) func()
	OnClosed(func()) func()
	OnFocus(func()) func()
	OnResize(func()) func()
	OnMove(func()) func()
	OnMaximize(func()) func()
	OnUnmaximize(func()) func()
	OnEnterFullScreen(func()) func()
	OnLeaveFullScreen(func()) func()
	Close()
	IsDestroyed() bool
}

// WindowsOptions supplies the application-owned pieces needed to create a
// window: a Controller, a Shell, and a native window host. NewShell is
// optional and exists so tests can control the Shell's command scheduling.
type WindowsOptions struct {
	NewController      func() (*app.Controller, error)
	NewShell           func(*app.Controller) *shell
	NewWindow          func(func(*ui.Context)) WindowHost
	SetApplicationMenu func(*mygo.Menu)
}

type windowEntry struct {
	shell *shell
	host  WindowHost
}

// Windows owns one independent Controller and Shell per Project window.
// Closing a window removes its entry; menu refreshes never revisit hosts that
// have gone away.
type Windows struct {
	mu      sync.Mutex
	options WindowsOptions
	mac     bool
	entries []*windowEntry
}

func NewWindows(options WindowsOptions) *Windows {
	if options.NewShell == nil {
		options.NewShell = newShell
	}
	return &Windows{options: options, mac: runtime.GOOS == "darwin"}
}

// Open creates a window, optionally opening projectPath in it. The window is
// registered before it can receive events, and failures creating the
// Controller or host leave no entry behind.
func (w *Windows) Open(projectPath string) (*windowEntry, error) {
	if w.options.NewController == nil || w.options.NewWindow == nil {
		return nil, errors.New("window manager is missing a constructor")
	}
	controller, err := w.options.NewController()
	if err != nil {
		return nil, err
	}
	shell := w.options.NewShell(controller)
	if shell == nil {
		_ = controller.Close()
		return nil, errors.New("create window: no shell")
	}
	entry := &windowEntry{shell: shell}
	shell.SetProjectWindowOpener(func(path string) {
		if _, err := w.Open(path); err != nil {
			shell.setError(err)
		}
	})
	host := w.options.NewWindow(shell.View)
	if host == nil {
		_ = controller.Close()
		return nil, errors.New("create window: no host")
	}
	entry.host = host

	w.mu.Lock()
	w.entries = append(w.entries, entry)
	w.mu.Unlock()

	shell.onClosed = func() { w.remove(entry) }
	if w.mac {
		shell.onFocus = func() { w.installMenu(entry) }
	}
	shell.attachHost(host)
	w.installMenu(entry)
	if projectPath != "" {
		shell.openProject(projectPath)
	}
	return entry, nil
}

// Count reports the registered windows.
func (w *Windows) Count() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.entries)
}

func (w *Windows) snapshot() []*windowEntry {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]*windowEntry(nil), w.entries...)
}

// remove unregisters entry and stops its Shell from touching the closed host.
func (w *Windows) remove(entry *windowEntry) {
	w.mu.Lock()
	index := -1
	for i, candidate := range w.entries {
		if candidate == entry {
			index = i
			break
		}
	}
	if index < 0 {
		w.mu.Unlock()
		return
	}
	w.entries = append(w.entries[:index], w.entries[index+1:]...)
	w.mu.Unlock()

	entry.shell.detach()
	go func() { _ = entry.shell.controller.Close() }()
}

// RefreshSystem refreshes the system-derived state of every live window.
func (w *Windows) RefreshSystem() {
	for _, entry := range w.snapshot() {
		if entry.host.IsDestroyed() {
			w.remove(entry)
			continue
		}
		entry.shell.RefreshSystem()
	}
}

// RefreshAll refreshes system state and rebuilds every live window's menu.
func (w *Windows) RefreshAll() {
	for _, entry := range w.snapshot() {
		if entry.host.IsDestroyed() {
			w.remove(entry)
			continue
		}
		entry.shell.RefreshSystem()
		w.installMenu(entry)
	}
}

// InstallMenus rebuilds the menu of each live window after a language change.
func (w *Windows) InstallMenus() {
	for _, entry := range w.snapshot() {
		if entry.host.IsDestroyed() {
			w.remove(entry)
			continue
		}
		w.installMenu(entry)
	}
}

// CloseAll closes every window without asking about unsaved documents. Quit
// still uses mygo's normal window close path.
func (w *Windows) CloseAll() {
	for _, entry := range w.snapshot() {
		entry.shell.allowWindowClose = true
		entry.host.Close()
		w.remove(entry)
	}
}

func (w *Windows) installMenu(entry *windowEntry) {
	messages := entry.shell.Messages()
	actions := menuActions{
		newWindow: func() {
			if _, err := w.Open(""); err != nil {
				entry.shell.setError(err)
			}
		},
		openProject:            entry.shell.ChooseProject,
		openProjectInNewWindow: func() { w.openInNewWindow(entry) },
		save:                   entry.shell.Save,
		preferences:            func() { entry.shell.ExecuteCommand(app.CommandPreferences) },
		checkUpdates:           func() { entry.shell.ExecuteCommand(app.CommandCheckUpdates) },
		search:                 entry.shell.ShowSearch,
		commands:               func() { entry.shell.ExecuteCommand(app.CommandShowAll) },
	}
	menu := mygo.NewMenu(menuItems(messages, w.mac, actions))
	if entry.host.IsDestroyed() {
		w.remove(entry)
		return
	}
	entry.host.SetMenu(menu)
	if w.mac && w.options.SetApplicationMenu != nil {
		w.options.SetApplicationMenu(menu)
	}
}

// openInNewWindow asks for a Project first, so cancelling the picker never
// leaves an empty window behind.
func (w *Windows) openInNewWindow(entry *windowEntry) {
	entry.shell.run(func() {
		paths, err := entry.shell.pickProject()
		if err != nil {
			entry.shell.setError(err)
			return
		}
		if len(paths) == 0 {
			return
		}
		entry.shell.update(func() {
			if _, err := w.Open(paths[0]); err != nil {
				entry.shell.setError(err)
			}
		})
	})
}

type menuActions struct {
	newWindow              func()
	openProject            func()
	openProjectInNewWindow func()
	save                   func()
	preferences            func()
	checkUpdates           func()
	search                 func()
	commands               func()
}

func menuClick(action func()) func(*mygo.MenuItem, *mygo.Window) {
	if action == nil {
		return nil
	}
	return func(*mygo.MenuItem, *mygo.Window) { action() }
}

// menuItems builds one window's menu template. macOS keeps Preferences and
// Quit in the application menu; other platforms put them in File.
func menuItems(messages app.Messages, mac bool, actions menuActions) []*mygo.MenuItem {
	file := []*mygo.MenuItem{
		{Label: messages.Text(app.KeyNewWindow), Accelerator: "Cmd+N", Click: menuClick(actions.newWindow)},
		{Label: messages.Text(app.KeyOpenProject), Accelerator: "Cmd+O", Click: menuClick(actions.openProject)},
		{Label: messages.Text(app.KeyOpenProjectInNewWindow), Accelerator: "CmdOrCtrl+Shift+O", Click: menuClick(actions.openProjectInNewWindow)},
		mygo.Separator(),
		{Label: messages.Text(app.KeySave), Accelerator: "Cmd+S", Click: menuClick(actions.save)},
	}
	if mac {
		file = append(file,
			mygo.Separator(),
			&mygo.MenuItem{Role: mygo.RoleClose},
		)
	} else {
		file = append(file,
			mygo.Separator(),
			&mygo.MenuItem{Label: messages.Text(app.KeyCheckForUpdates), Click: menuClick(actions.checkUpdates)},
			&mygo.MenuItem{Label: messages.Text(app.KeyPreferences), Accelerator: "CmdOrCtrl+,", Click: menuClick(actions.preferences)},
			mygo.Separator(),
			&mygo.MenuItem{Role: mygo.RoleQuit},
		)
	}

	items := make([]*mygo.MenuItem, 0, 6)
	if mac {
		items = append(items, &mygo.MenuItem{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout},
			{Label: messages.Text(app.KeyCheckForUpdates), Click: menuClick(actions.checkUpdates)},
			mygo.Separator(),
			{Label: messages.Text(app.KeyPreferences), Accelerator: "CmdOrCtrl+,", Click: menuClick(actions.preferences)},
			mygo.Separator(),
			{Role: mygo.RoleServices},
			mygo.Separator(),
			{Role: mygo.RoleHide},
			{Role: mygo.RoleHideOthers},
			{Role: mygo.RoleUnhide},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		}})
	}
	items = append(items,
		&mygo.MenuItem{Label: messages.Text(app.KeyFile), Submenu: file},
		&mygo.MenuItem{Role: mygo.RoleEditMenu},
		&mygo.MenuItem{Label: messages.Text(app.KeySearchMenu), Submenu: []*mygo.MenuItem{
			{Label: messages.Text(app.KeyFindInProject), Accelerator: "CmdOrCtrl+Shift+F", Click: menuClick(actions.search)},
		}},
		&mygo.MenuItem{Label: messages.Text(app.KeyCommands), Submenu: []*mygo.MenuItem{
			{Label: messages.Text(app.KeyCommands), Accelerator: "CmdOrCtrl+Shift+P", Click: menuClick(actions.commands)},
		}},
		&mygo.MenuItem{Role: mygo.RoleWindowMenu},
	)
	return items
}
