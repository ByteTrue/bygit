package desktop

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"bygit/internal/app"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type fakeWindowHost struct {
	mu        sync.Mutex
	menus     []*mygo.Menu
	onClose   func(*mygo.CloseEvent)
	onClosed  func()
	onFocus   func()
	destroyed bool
	updates   int
}

func (h *fakeWindowHost) Update(fn func()) {
	h.mu.Lock()
	h.updates++
	h.mu.Unlock()
	fn()
}

func (h *fakeWindowHost) SetMenu(menu *mygo.Menu) {
	h.mu.Lock()
	h.menus = append(h.menus, menu)
	h.mu.Unlock()
}

func (h *fakeWindowHost) OnClose(fn func(*mygo.CloseEvent)) func() {
	h.mu.Lock()
	h.onClose = fn
	h.mu.Unlock()
	return func() {}
}

func (h *fakeWindowHost) OnClosed(fn func()) func() {
	h.mu.Lock()
	h.onClosed = fn
	h.mu.Unlock()
	return func() {}
}

func (h *fakeWindowHost) OnFocus(fn func()) func() {
	h.mu.Lock()
	h.onFocus = fn
	h.mu.Unlock()
	return func() {}
}

func (h *fakeWindowHost) OnResize(func()) func()          { return func() {} }
func (h *fakeWindowHost) OnMove(func()) func()            { return func() {} }
func (h *fakeWindowHost) OnMaximize(func()) func()        { return func() {} }
func (h *fakeWindowHost) OnUnmaximize(func()) func()      { return func() {} }
func (h *fakeWindowHost) OnEnterFullScreen(func()) func() { return func() {} }
func (h *fakeWindowHost) OnLeaveFullScreen(func()) func() { return func() {} }

func (h *fakeWindowHost) Close() {
	h.mu.Lock()
	if h.destroyed {
		h.mu.Unlock()
		return
	}
	onClose := h.onClose
	h.mu.Unlock()
	if onClose != nil {
		event := &mygo.CloseEvent{}
		onClose(event)
		if event.DefaultPrevented() {
			return
		}
	}
	h.mu.Lock()
	if h.destroyed {
		h.mu.Unlock()
		return
	}
	h.destroyed = true
	onClosed := h.onClosed
	h.mu.Unlock()
	if onClosed != nil {
		onClosed()
	}
}

func (h *fakeWindowHost) IsDestroyed() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.destroyed
}

func (h *fakeWindowHost) menuCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.menus)
}

func (h *fakeWindowHost) lastMenu() *mygo.Menu {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.menus) == 0 {
		return nil
	}
	return h.menus[len(h.menus)-1]
}

func (h *fakeWindowHost) destroyWithoutEvent() {
	h.mu.Lock()
	h.destroyed = true
	h.mu.Unlock()
}

func menuItemByLabel(items []*mygo.MenuItem, label string) *mygo.MenuItem {
	for _, item := range items {
		if item.Label == label {
			return item
		}
	}
	return nil
}

func menuItemByRole(items []*mygo.MenuItem, role mygo.MenuRole) *mygo.MenuItem {
	for _, item := range items {
		if item.Role == role {
			return item
		}
	}
	return nil
}

func TestWindowMenuItemsLocalizeAndFollowPlatform(t *testing.T) {
	messages := app.MessagesFor(app.SimplifiedChinese)
	var calls []string
	actions := menuActions{
		newWindow:              func() { calls = append(calls, "new-window") },
		openProject:            func() { calls = append(calls, "open-project") },
		openProjectInNewWindow: func() { calls = append(calls, "open-project-in-new-window") },
		save:                   func() { calls = append(calls, "save") },
		preferences:            func() { calls = append(calls, "preferences") },
		search:                 func() { calls = append(calls, "search") },
		commands:               func() { calls = append(calls, "commands") },
	}

	mac := menuItems(messages, true, actions)
	if len(mac) == 0 || mac[0].Role != mygo.RoleAppMenu {
		t.Fatalf("macOS menu starts with %+v, want app menu", mac)
	}
	appMenu := mac[0]
	if item := menuItemByLabel(appMenu.Submenu, messages.Text(app.KeyPreferences)); item == nil || item.Accelerator != "CmdOrCtrl+," {
		t.Fatalf("macOS application menu preferences = %+v", item)
	}
	file := menuItemByLabel(mac, messages.Text(app.KeyFile))
	if file == nil {
		t.Fatalf("macOS menu has no File menu: %+v", mac)
	}
	newWindow := menuItemByLabel(file.Submenu, messages.Text(app.KeyNewWindow))
	if newWindow == nil || newWindow.Accelerator != "Cmd+N" {
		t.Fatalf("New Window item = %+v", newWindow)
	}
	if item := menuItemByLabel(file.Submenu, messages.Text(app.KeyOpenProject)); item == nil || item.Accelerator != "Cmd+O" {
		t.Fatalf("Open Project item = %+v", item)
	}
	inNew := menuItemByLabel(file.Submenu, messages.Text(app.KeyOpenProjectInNewWindow))
	if inNew == nil || inNew.Accelerator != "CmdOrCtrl+Shift+O" {
		t.Fatalf("Open Project in New Window item = %+v", inNew)
	}
	if item := menuItemByLabel(file.Submenu, messages.Text(app.KeySave)); item == nil || item.Accelerator != "Cmd+S" {
		t.Fatalf("Save item = %+v", item)
	}
	if menuItemByRole(file.Submenu, mygo.RoleClose) == nil {
		t.Fatal("macOS File menu has no Close role")
	}
	if menuItemByRole(file.Submenu, mygo.RoleQuit) != nil {
		t.Fatal("macOS File menu must not contain Quit; it belongs to the application menu")
	}
	if menuItemByRole(mac, mygo.RoleWindowMenu) == nil {
		t.Fatal("macOS menu has no Window menu")
	}

	for _, item := range []*mygo.MenuItem{newWindow, inNew, menuItemByLabel(file.Submenu, messages.Text(app.KeyOpenProject)), menuItemByLabel(file.Submenu, messages.Text(app.KeySave))} {
		item.Click(item, nil)
	}
	item := menuItemByLabel(appMenu.Submenu, messages.Text(app.KeyPreferences))
	item.Click(item, nil)
	if got := len(calls); got != 5 {
		t.Fatalf("menu actions called %d times: %v", got, calls)
	}
	wantCalls := []string{"new-window", "open-project-in-new-window", "open-project", "save", "preferences"}
	for i, want := range wantCalls {
		if calls[i] != want {
			t.Fatalf("menu call %d = %q, want %q (%v)", i, calls[i], want, calls)
		}
	}

	windows := menuItems(messages, false, actions)
	if menuItemByRole(windows, mygo.RoleAppMenu) != nil {
		t.Fatal("non-macOS menu must not use the macOS application menu role")
	}
	file = menuItemByLabel(windows, messages.Text(app.KeyFile))
	if file == nil {
		t.Fatalf("non-macOS menu has no File menu: %+v", windows)
	}
	if menuItemByRole(file.Submenu, mygo.RoleQuit) == nil {
		t.Fatal("non-macOS File menu has no Quit role")
	}
	if menuItemByLabel(file.Submenu, messages.Text(app.KeyPreferences)) == nil {
		t.Fatal("non-macOS File menu has no Preferences item")
	}
	if menuItemByRole(file.Submenu, mygo.RoleClose) != nil {
		t.Fatal("non-macOS File menu must not use the macOS-only Close role")
	}
	if menuItemByRole(windows, mygo.RoleWindowMenu) == nil {
		t.Fatal("non-macOS menu has no Window menu")
	}
}

func TestWindowMenuItemsExposeCheckForUpdates(t *testing.T) {
	messages := app.Messages{}
	calls := 0
	actions := menuActions{checkUpdates: func() { calls++ }}
	for _, mac := range []bool{true, false} {
		items := menuItems(messages, mac, actions)
		var item *mygo.MenuItem
		if mac {
			appMenu := menuItemByRole(items, mygo.RoleAppMenu)
			if appMenu == nil {
				t.Fatal("macOS menu has no application menu")
			}
			item = menuItemByLabel(appMenu.Submenu, messages.Text(app.KeyCheckForUpdates))
		} else {
			file := menuItemByLabel(items, messages.Text(app.KeyFile))
			if file == nil {
				t.Fatal("non-macOS menu has no File menu")
			}
			item = menuItemByLabel(file.Submenu, messages.Text(app.KeyCheckForUpdates))
		}
		if item == nil {
			t.Fatalf("macOS=%v menu has no Check for Updates item", mac)
		}
		item.Click(item, nil)
	}
	if calls != 2 {
		t.Fatalf("Check for Updates menu action called %d times, want 2", calls)
	}
}

func newWindowTestManager(t *testing.T) (*Windows, *[]*app.Controller, *[]*fakeWindowHost) {
	t.Helper()
	var controllers []*app.Controller
	var hosts []*fakeWindowHost
	manager := NewWindows(WindowsOptions{
		NewController: func() (*app.Controller, error) {
			controller := app.NewControllerWithStateDir(t.TempDir())
			controllers = append(controllers, controller)
			return controller, nil
		},
		NewShell: func(controller *app.Controller) *shell {
			shell := newShell(controller)
			shell.run = func(fn func()) { fn() }
			shell.update = func(fn func()) { fn() }
			return shell
		},
		NewWindow: func(view func(*ui.Context)) WindowHost {
			host := &fakeWindowHost{}
			hosts = append(hosts, host)
			return host
		},
	})
	t.Cleanup(func() {
		manager.CloseAll()
		for _, controller := range controllers {
			_ = controller.Close()
		}
	})
	return manager, &controllers, &hosts
}

func writeProjectFile(t *testing.T, root, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTwoWindowsKeepProjectsAndDocumentsIndependent(t *testing.T) {
	rootA := t.TempDir()
	rootB := t.TempDir()
	writeProjectFile(t, rootA, "a.txt", "first")
	writeProjectFile(t, rootB, "b.txt", "second")
	writeProjectFile(t, rootB, "c.txt", "third")

	manager, controllers, hosts := newWindowTestManager(t)
	first, err := manager.Open(rootA)
	if err != nil {
		t.Fatal(err)
	}
	second, err := manager.Open(rootB)
	if err != nil {
		t.Fatal(err)
	}
	if manager.Count() != 2 {
		t.Fatalf("window count = %d, want 2", manager.Count())
	}
	if len(*controllers) != 2 || (*controllers)[0] == (*controllers)[1] {
		t.Fatal("windows must own independent controllers")
	}
	if got := first.shell.controller.Snapshot().Project.Root; got != rootA {
		t.Fatalf("first window project = %q, want %q", got, rootA)
	}
	if got := second.shell.controller.Snapshot().Project.Root; got != rootB {
		t.Fatalf("second window project = %q, want %q", got, rootB)
	}

	first.shell.openDocument("a.txt")
	second.shell.openDocument("b.txt")
	firstState := first.shell.controller.Snapshot()
	secondState := second.shell.controller.Snapshot()
	if firstState.Document.Path != "a.txt" || secondState.Document.Path != "b.txt" {
		t.Fatalf("active documents = %q / %q", firstState.Document.Path, secondState.Document.Path)
	}
	if len(firstState.Documents) != 1 || firstState.Documents[0].Path != "a.txt" {
		t.Fatalf("first window documents = %+v", firstState.Documents)
	}
	if len(secondState.Documents) != 1 || secondState.Documents[0].Path != "b.txt" {
		t.Fatalf("second window documents = %+v", secondState.Documents)
	}

	if err := first.shell.controller.EditDocument("dirty first"); err != nil {
		t.Fatal(err)
	}
	if !first.shell.controller.Snapshot().Document.Dirty {
		t.Fatal("editing the first window did not dirty its document")
	}
	if second.shell.controller.Snapshot().Document.Dirty {
		t.Fatal("editing the first window dirtied the second window's document")
	}

	// A dirty close is cancelled and keeps the window registered.
	(*hosts)[0].Close()
	if manager.Count() != 2 {
		t.Fatalf("cancelled close removed the window; count = %d", manager.Count())
	}
	if (*hosts)[0].IsDestroyed() {
		t.Fatal("cancelled close destroyed the window")
	}

	first.shell.resolveClose(app.CloseDiscard)
	if manager.Count() != 1 {
		t.Fatalf("closing the first window left %d registered windows", manager.Count())
	}
	if !(*hosts)[0].IsDestroyed() {
		t.Fatal("closing the first window left its host alive")
	}
	if (*hosts)[1].IsDestroyed() {
		t.Fatal("closing the first window destroyed the second window")
	}

	// Menu rebuilds must not touch or resurrect the closed window.
	closedMenus := (*hosts)[0].menuCount()
	openMenus := (*hosts)[1].menuCount()
	manager.InstallMenus()
	if got := (*hosts)[0].menuCount(); got != closedMenus {
		t.Fatalf("menu rebuild touched the closed window: %d -> %d", closedMenus, got)
	}
	if got := (*hosts)[1].menuCount(); got != openMenus+1 {
		t.Fatalf("menu rebuild did not refresh the open window: %d -> %d", openMenus, got)
	}

	// The surviving window still operates on its own project.
	second.shell.openDocument("c.txt")
	if got := second.shell.controller.Snapshot().Document.Path; got != "c.txt" {
		t.Fatalf("surviving window opened %q, want c.txt", got)
	}
	if got := first.shell.controller.Snapshot().Document.Path; got != "a.txt" {
		t.Fatalf("closed window controller changed to %q", got)
	}
}

func TestOpenProjectInNewWindowCancelCreatesNothing(t *testing.T) {
	if err := os.MkdirAll(filepath.Join(t.TempDir(), "unused"), 0o755); err != nil {
		t.Fatal(err)
	}
	manager, controllers, hosts := newWindowTestManager(t)
	entry, err := manager.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	entry.shell.pickProject = func() ([]string, error) { return nil, nil }
	manager.openInNewWindow(entry)
	if manager.Count() != 1 || len(*controllers) != 1 || len(*hosts) != 1 {
		t.Fatalf("cancelled open created a window: count=%d controllers=%d hosts=%d", manager.Count(), len(*controllers), len(*hosts))
	}

	chosen := t.TempDir()
	entry.shell.pickProject = func() ([]string, error) { return []string{chosen}, nil }
	manager.openInNewWindow(entry)
	if manager.Count() != 2 || len(*controllers) != 2 || len(*hosts) != 2 {
		t.Fatalf("chosen project did not create a window: count=%d controllers=%d hosts=%d", manager.Count(), len(*controllers), len(*hosts))
	}
	if got := (*controllers)[1].Snapshot().Project.Root; got != chosen {
		t.Fatalf("new window project = %q, want %q", got, chosen)
	}

	entry.shell.pickProject = func() ([]string, error) { return nil, errors.New("dialog failed") }
	manager.openInNewWindow(entry)
	if manager.Count() != 2 {
		t.Fatalf("failed picker created a window: count = %d", manager.Count())
	}
}

func TestOpenProjectInNewWindowMenuFromEmptyWindow(t *testing.T) {
	manager, controllers, hosts := newWindowTestManager(t)
	entry, err := manager.Open("")
	if err != nil {
		t.Fatal(err)
	}
	if root := entry.shell.controller.Snapshot().Project.Root; root != "" {
		t.Fatalf("initial window project = %q, want none", root)
	}
	chosen := t.TempDir()
	entry.shell.pickProject = func() ([]string, error) { return []string{chosen}, nil }

	menu := (*hosts)[0].lastMenu()
	if menu == nil {
		t.Fatal("empty window has no menu")
	}
	messages := (*controllers)[0].Snapshot().Messages
	file := menuItemByLabel(menu.Items(), messages.Text(app.KeyFile))
	if file == nil {
		t.Fatal("empty window menu has no File menu")
	}
	openInNew := menuItemByLabel(file.Submenu, messages.Text(app.KeyOpenProjectInNewWindow))
	if openInNew == nil {
		t.Fatal("File menu has no Open Project in New Window item")
	}
	openInNew.Click(openInNew, nil)
	if manager.Count() != 2 || len(*controllers) != 2 {
		t.Fatalf("menu created %d windows, want 2", manager.Count())
	}
	if root := (*controllers)[1].Snapshot().Project.Root; root != chosen {
		t.Fatalf("new window project = %q, want %q", root, chosen)
	}

	entry.shell.pickProject = func() ([]string, error) { return nil, nil }
	openInNew.Click(openInNew, nil)
	if manager.Count() != 2 {
		t.Fatalf("cancelled menu action left %d windows", manager.Count())
	}
}

func TestNewWindowMenuActionOpensWindow(t *testing.T) {
	manager, controllers, hosts := newWindowTestManager(t)
	if _, err := manager.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	menu := (*hosts)[0].lastMenu()
	if menu == nil {
		t.Fatal("window has no menu")
	}
	file := menuItemByLabel(menu.Items(), (*controllers)[0].Snapshot().Messages.Text(app.KeyFile))
	if file == nil {
		t.Fatal("window menu has no File menu")
	}
	newWindow := menuItemByLabel(file.Submenu, (*controllers)[0].Snapshot().Messages.Text(app.KeyNewWindow))
	if newWindow == nil {
		t.Fatal("File menu has no New Window item")
	}
	newWindow.Click(newWindow, nil)
	if manager.Count() != 2 {
		t.Fatalf("New Window action left %d windows", manager.Count())
	}
	if root := (*controllers)[1].Snapshot().Project.Root; root != "" {
		t.Fatalf("New Window action opened project %q, want an empty window", root)
	}
}

func TestManagerPrunesDestroyedWindowsAndReportsOpenErrors(t *testing.T) {
	manager, controllers, hosts := newWindowTestManager(t)
	if _, err := manager.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	(*hosts)[0].destroyWithoutEvent()
	manager.InstallMenus()
	if manager.Count() != 0 {
		t.Fatalf("destroyed window stayed registered: count = %d", manager.Count())
	}
	if err := (*controllers)[0].Close(); err != nil {
		t.Fatal(err)
	}

	expected := errors.New("preferences unavailable")
	failing := NewWindows(WindowsOptions{
		NewController: func() (*app.Controller, error) { return nil, expected },
		NewShell: func(controller *app.Controller) *shell {
			return newShell(controller)
		},
		NewWindow: func(func(*ui.Context)) WindowHost {
			t.Fatal("NewWindow called after controller creation failed")
			return nil
		},
	})
	if _, err := failing.Open(t.TempDir()); !errors.Is(err, expected) {
		t.Fatalf("Open error = %v, want %v", err, expected)
	}
	if failing.Count() != 0 {
		t.Fatalf("failed Open left %d windows", failing.Count())
	}
}
