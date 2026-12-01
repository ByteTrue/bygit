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
	controller := app.NewController()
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

func TestExplorerCreatesFileThroughSharedController(t *testing.T) {
	root := t.TempDir()
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("File operation path"); err != nil {
		t.Fatal(err)
	}
	tt.Type("created.txt")
	if err := tt.Click("New File"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if _, err := os.Stat(filepath.Join(root, "created.txt")); err != nil {
		t.Fatalf("New File did not create disk file: %v", err)
	}
	if !tt.HasText("created.txt") {
		t.Fatalf("created file did not appear in Explorer: %v", tt.Texts())
	}
}

func TestExplorerRenameRetargetsOpenEditor(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "old.txt"), []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if err := tt.Click("old.txt"); err != nil {
		t.Fatal(err)
	}
	shell.pathInput = "renamed.txt"
	tt.Frame()

	if err := tt.Click("Rename"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if _, err := os.Stat(filepath.Join(root, "renamed.txt")); err != nil {
		t.Fatalf("Rename did not rename disk file: %v", err)
	}
	document := controller.Snapshot().Document
	if document.Path != "renamed.txt" || document.Name != "renamed.txt" {
		t.Fatalf("open Document after rename = %+v, want renamed.txt path and name", document)
	}
}

func TestQuickOpenSearchesAndOpensProjectRelativeMatch(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "Guide.md"), []byte("guide"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "other.txt"), []byte("other"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("Quick open"); err != nil {
		t.Fatal(err)
	}
	tt.Type("gui")
	tt.Frame()
	if !tt.HasText("docs/Guide.md") {
		t.Fatalf("Quick open results do not include relative match: %v", tt.Texts())
	}
	if err := tt.Click("docs/Guide.md"); err != nil {
		t.Fatal(err)
	}

	if document := controller.Snapshot().Document; document.Path != "docs/Guide.md" || document.Text != "guide" {
		t.Fatalf("Quick open opened Document %+v", document)
	}
}

func TestExplorerCopyPathUsesSelectedItem(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	platform := &desktopPlatform{}
	controller := app.NewController(platform)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.selectedPath = "note.txt"
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("Copy Path"); err != nil {
		t.Fatal(err)
	}

	if want := filepath.Join(root, "note.txt"); platform.copied != want {
		t.Fatalf("copied path = %q, want %q", platform.copied, want)
	}
}

func TestExplorerRevealUsesSelectedItem(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	platform := &desktopPlatform{}
	controller := app.NewController(platform)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.selectedPath = "note.txt"
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("Reveal"); err != nil {
		t.Fatal(err)
	}

	if want := filepath.Join(root, "note.txt"); platform.revealed != want {
		t.Fatalf("revealed path = %q, want %q", platform.revealed, want)
	}
}

type desktopPlatform struct {
	copied   string
	revealed string
}

func (p *desktopPlatform) CopyText(_ context.Context, text string) error {
	p.copied = text
	return nil
}

func (p *desktopPlatform) Reveal(_ context.Context, path string) error {
	p.revealed = path
	return nil
}

func TestExplorerDeleteRequiresNativeConfirmation(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.selectedPath = "note.txt"
	confirmedPath := ""
	shell.confirmDelete = func(path string) (bool, error) {
		confirmedPath = path
		return false, nil
	}
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}

	if confirmedPath != "note.txt" {
		t.Fatalf("confirmation path = %q, want note.txt", confirmedPath)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("cancelled Delete removed disk file: %v", err)
	}

	shell.confirmDelete = func(string) (bool, error) { return true, nil }
	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("confirmed Delete left file on disk or returned unexpected error: %v", err)
	}
}

func TestExplorerMoveUsesSelectedPathAndDestination(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "archive"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.selectedPath = "note.txt"
	shell.pathInput = "archive/note.txt"
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("Move"); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(root, "archive", "note.txt")); err != nil {
		t.Fatalf("Move did not move disk file: %v", err)
	}
}

func TestExplorerCreatesDirectoryThroughSharedController(t *testing.T) {
	root := t.TempDir()
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.pathInput = "docs"
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("New Folder"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if info, err := os.Stat(filepath.Join(root, "docs")); err != nil || !info.IsDir() {
		t.Fatalf("New Folder info=%v, err=%v", info, err)
	}
}

func TestBackgroundCommandsInvalidateTheNativeView(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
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
	controller := app.NewController()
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
