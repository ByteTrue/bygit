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

func TestMarkdownPreviewModesUseTheSharedController(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# Native preview\n\nA rendered paragraph.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.openProject(root)
	shell.openDocument("README.md")
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if controller.MarkdownState().Mode != app.MarkdownSource {
		t.Fatalf("initial Markdown mode = %q, want source", controller.MarkdownState().Mode)
	}
	tt.Click("Preview")
	tt.Frame()
	if controller.MarkdownState().Mode != app.MarkdownPreview || !tt.HasText("Native preview") || !tt.HasText("A rendered paragraph.") {
		t.Fatalf("Preview did not render through the controller: mode=%q texts=%v", controller.MarkdownState().Mode, tt.Texts())
	}
	tt.Click("Split")
	tt.Frame()
	if controller.MarkdownState().Mode != app.MarkdownSplit {
		t.Fatalf("Split mode = %q", controller.MarkdownState().Mode)
	}
	tt.Click("Source")
	tt.Frame()
	if controller.MarkdownState().Mode != app.MarkdownSource {
		t.Fatalf("Source mode = %q", controller.MarkdownState().Mode)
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
