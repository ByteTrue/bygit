package app_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"bygit/internal/app"
)

func TestOpenProjectShowsExplorerAndDirectoryTree(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"z-last.txt":    "last",
		"alpha.txt":     "first",
		"docs/guide.md": "# Guide\n",
	} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatalf("open ordinary directory: %v", err)
	}

	state := controller.Snapshot()
	if state.Project.Root != root || state.Project.Name != filepath.Base(root) {
		t.Fatalf("Project = %+v, want root %q", state.Project, root)
	}
	if state.Sidebar != app.SidebarExplorer {
		t.Fatalf("initial sidebar = %q, want Explorer", state.Sidebar)
	}
	wantTree := []app.Entry{
		{Path: "docs", Name: "docs", Directory: true, Children: []app.Entry{
			{Path: "docs/guide.md", Name: "guide.md"},
		}},
		{Path: "alpha.txt", Name: "alpha.txt"},
		{Path: "z-last.txt", Name: "z-last.txt"},
	}
	if !reflect.DeepEqual(state.Entries, wantTree) {
		t.Fatalf("Explorer tree = %#v, want %#v", state.Entries, wantTree)
	}
}

func TestSelectedTextCanBeEditedAndManuallySaved(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	original := "hello 世界 🌍" + "\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatalf("open text file: %v", err)
	}
	if got := controller.Snapshot().Document.Text; got != original {
		t.Fatalf("Document.Text = %q, want %q", got, original)
	}
	if controller.Snapshot().Document.Dirty {
		t.Fatal("newly opened document is dirty")
	}

	edited := "updated 中文 🚀" + "\nsecond line" + "\n"
	if err := controller.EditDocument(edited); err != nil {
		t.Fatalf("edit text: %v", err)
	}
	if !controller.Snapshot().Document.Dirty {
		t.Fatal("edited document is not marked dirty")
	}
	beforeSave, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(beforeSave) != original {
		t.Fatalf("edit wrote to disk before Save: %q", beforeSave)
	}

	if err := controller.SaveDocument(context.Background()); err != nil {
		t.Fatalf("manual Save: %v", err)
	}
	afterSave, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(afterSave) != edited {
		t.Fatalf("saved file = %q, want %q", afterSave, edited)
	}
	if controller.Snapshot().Document.Dirty {
		t.Fatal("document remains dirty after successful Save")
	}
}

func TestOpenDocumentCannotEscapeProjectRoot(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "project")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	secret := []byte("do not open")
	if err := os.WriteFile(filepath.Join(parent, "secret.txt"), secret, 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	if err := controller.OpenDocument(context.Background(), "../secret.txt"); err == nil {
		t.Fatal("opening a file outside the Project root succeeded")
	}
	if got := controller.Snapshot().Document.Path; got != "" {
		t.Fatalf("outside document was selected: %q", got)
	}
}

func TestOpeningAnotherProjectReplacesTheSingleWindowRoot(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	if err := os.WriteFile(filepath.Join(first, "first.txt"), []byte("first"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(second, "second.txt"), []byte("second"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "first.txt"); err != nil {
		t.Fatal(err)
	}

	if err := controller.OpenProject(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	state := controller.Snapshot()
	if state.Project.Root != second {
		t.Fatalf("Project.Root = %q, want replacement root %q", state.Project.Root, second)
	}
	if state.Document.Path != "" {
		t.Fatalf("previous Project document is still open: %+v", state.Document)
	}
	if len(state.Entries) != 1 || state.Entries[0].Path != "second.txt" {
		t.Fatalf("Explorer did not switch to replacement root: %+v", state.Entries)
	}
}

func TestFailedSavePreservesUnsavedChanges(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved edit"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := controller.SaveDocument(context.Background()); err == nil {
		t.Fatal("Save succeeded with a directory at the document path")
	}
	document := controller.Snapshot().Document
	if document.Text != "unsaved edit" || !document.Dirty {
		t.Fatalf("failed Save lost unsaved state: %+v", document)
	}
}

func TestControllerSupportsBackgroundCommandsWithUISnapshots(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 100 {
			_ = controller.EditDocument("background edit")
		}
	}()
	for {
		select {
		case <-done:
			return
		default:
			_ = controller.Snapshot()
		}
	}
}
