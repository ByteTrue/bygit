package desktop

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func TestExplorerEditorAndSaveShareControllerCommands(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if !tt.HasText("Explorer") || !tt.HasText("note.txt") {
		t.Fatalf("Project did not open in Explorer: %v", tt.Texts())
	}

	tt.Click("note.txt")
	if got := controller.Snapshot().Document.Path; got != "note.txt" {
		t.Fatalf("Explorer click selected %q", got)
	}
	tt.Frame()
	tt.ClickAt(500, 150)
	tt.Type("edited ")
	tt.Frame()
	if !controller.Snapshot().Document.Dirty {
		t.Fatalf("typing in the native editor did not reach the controller: buffer=%q document=%+v", shell.editor.Buffer.String(), controller.Snapshot().Document)
	}
	want := shell.editor.Buffer.String()
	if want == "original" {
		t.Fatal("editor text did not change")
	}
	tt.Click("Save")

	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != want {
		t.Fatalf("Save wrote %q, want %q", contents, want)
	}
	if controller.Snapshot().Document.Dirty {
		t.Fatal("Save left the document dirty")
	}
}

func TestBackgroundCommandsInvalidateTheNativeView(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	updates := 0
	shell.update = func(fn func()) { updates++; fn() }

	shell.openProject(root)
	shell.openDocument("note.txt")
	if updates != 2 {
		t.Fatalf("successful background commands caused %d view updates, want 2", updates)
	}
}

func TestFirstOpenProjectUsesDirectoryPickerAndShowsExplorer(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.pickProject = func() ([]string, error) { return []string{root}, nil }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if !tt.HasText("Open Project…") {
		t.Fatalf("welcome screen has no Open Project action: %v", tt.Texts())
	}

	if err := tt.Click("Open Project…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := controller.Snapshot().Project.Root; got != root {
		t.Fatalf("Open Project selected %q, want %q", got, root)
	}
	if !tt.HasText("Explorer") || !tt.HasText("note.txt") {
		t.Fatalf("first Project did not show Explorer: %v", tt.Texts())
	}
}
func TestNativeTabsSwitchAndDirtyCloseConfirmation(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{"a.txt": "alpha", "b.txt": "beta"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := controller.OpenDocument(context.Background(), name); err != nil {
			t.Fatal(err)
		}
	}
	if err := controller.SelectDocument("a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("alpha draft"); err != nil {
		t.Fatal(err)
	}
	if err := controller.SelectDocument("b.txt"); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if !tt.HasText("a.txt •") || !tt.HasText("b.txt") {
		t.Fatalf("native tabs are missing: %v", tt.Texts())
	}
	if err := tt.Click("a.txt •"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := controller.Snapshot().Document; got.Path != "a.txt" || got.Text != "alpha draft" {
		t.Fatalf("tab click selected %+v", got)
	}

	if err := tt.Click("Close Tab"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Unsaved Changes") || controller.Snapshot().CloseRequest == nil {
		t.Fatalf("dirty Close Tab did not confirm: %v", tt.Texts())
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(controller.Snapshot().Documents) != 2 || !controller.Snapshot().Document.Dirty {
		t.Fatal("Cancel closed the dirty tab")
	}
	if err := tt.Click("Close Tab"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Don't Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(controller.Snapshot().Documents) != 1 || controller.Snapshot().Documents[0].Path != "b.txt" {
		t.Fatalf("Don't Save left tabs %+v", controller.Snapshot().Documents)
	}
	contents, err := os.ReadFile(filepath.Join(root, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "alpha" {
		t.Fatalf("Don't Save wrote original: %q", contents)
	}
}
func TestNativeRecoveryComparisonRestoresWithoutWritingOriginal(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	stateDir := t.TempDir()
	crashed := app.NewControllerWithStateDir(stateDir)
	if err := crashed.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := crashed.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := crashed.EditDocument("recovered draft"); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	for _, text := range []string{"Recovery Available", "Original on Disk", "Recovered Changes", "original", "recovered draft"} {
		if !tt.HasText(text) {
			t.Fatalf("recovery comparison is missing %q: %v", text, tt.Texts())
		}
	}

	if err := tt.Click("Restore to Editor"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	document := controller.Snapshot().Document
	if document.Text != "recovered draft" || !document.Dirty || len(controller.Snapshot().Recoveries) != 0 {
		t.Fatalf("restore did not produce a dirty recovered tab: %+v", document)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "original" {
		t.Fatalf("Restore to Editor wrote original: %q", contents)
	}
}
func TestNativeRecoveryCanBeDiscarded(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	stateDir := t.TempDir()
	crashed := app.NewControllerWithStateDir(stateDir)
	if err := crashed.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := crashed.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := crashed.EditDocument("unwanted draft"); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("Discard Recovery"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	state := controller.Snapshot()
	if len(state.Recoveries) != 0 || state.Document.Text != "original" || state.Document.Dirty {
		t.Fatalf("discard changed the original document or retained recovery: %+v", state)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "original" {
		t.Fatalf("Discard Recovery wrote original: %q", contents)
	}
}
func TestNativeSidebarSelectionUsesPersistentControllerState(t *testing.T) {
	root := t.TempDir()
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if controller.Snapshot().Sidebar != app.SidebarSourceControl || !tt.HasText("Source Control") {
		t.Fatalf("Source Control sidebar was not selected: %+v %v", controller.Snapshot().Sidebar, tt.Texts())
	}
	if err := tt.Click("Explorer"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if controller.Snapshot().Sidebar != app.SidebarExplorer || !tt.HasText("Files") {
		t.Fatalf("Explorer sidebar was not selected: %+v %v", controller.Snapshot().Sidebar, tt.Texts())
	}
}
