package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"bygit/internal/app"
)

func TestCreateFileAddsFileToDiskAndExplorer(t *testing.T) {
	controller, root := openExplorerProject(t)

	if err := controller.CreateFile(context.Background(), "new.txt"); err != nil {
		t.Fatalf("create file: %v", err)
	}

	contents, err := os.ReadFile(filepath.Join(root, "new.txt"))
	if err != nil {
		t.Fatalf("created file was not on disk: %v", err)
	}
	if len(contents) != 0 {
		t.Fatalf("new file contents = %q, want empty", contents)
	}
	if want := []app.Entry{{Path: "new.txt", Name: "new.txt"}}; !reflect.DeepEqual(controller.Snapshot().Entries, want) {
		t.Fatalf("Explorer = %#v, want %#v", controller.Snapshot().Entries, want)
	}
}

func TestCopyPathCopiesAbsoluteProjectPath(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.md"), []byte("note"), 0o644); err != nil {
		t.Fatal(err)
	}
	platform := &recordingPlatform{}
	controller := newExplorerControllerWithPlatform(t, platform)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	path, err := controller.CopyPath(context.Background(), "note.md")
	if err != nil {
		t.Fatalf("copy path: %v", err)
	}
	if want := filepath.Join(root, "note.md"); path != want || platform.copied != want {
		t.Fatalf("CopyPath = %q, platform copied %q; want %q", path, platform.copied, want)
	}
}

func TestRevealOpensAbsoluteProjectPathInFileManager(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.md"), []byte("note"), 0o644); err != nil {
		t.Fatal(err)
	}
	platform := &recordingPlatform{}
	controller := newExplorerControllerWithPlatform(t, platform)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	if err := controller.Reveal(context.Background(), "note.md"); err != nil {
		t.Fatalf("reveal path: %v", err)
	}
	if want := filepath.Join(root, "note.md"); platform.revealed != want {
		t.Fatalf("platform revealed %q, want %q", platform.revealed, want)
	}
}

func newExplorerControllerWithPlatform(t *testing.T, platform app.Platform) *app.Controller {
	t.Helper()
	controller, err := app.NewControllerWithOptions(app.Options{ConfigDir: t.TempDir(), Platform: platform})
	if err != nil {
		t.Fatal(err)
	}
	return controller
}

type recordingPlatform struct {
	copied   string
	revealed string
	opened   string
}

func (p *recordingPlatform) CopyText(_ context.Context, text string) error {
	p.copied = text
	return nil
}

func (p *recordingPlatform) Reveal(_ context.Context, path string) error {
	p.revealed = path
	return nil
}

func (p *recordingPlatform) OpenFile(_ context.Context, path string) error {
	p.opened = path
	return nil
}

func TestOpenDocumentRejectsSymlinkOutsideProject(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks may require elevated Windows privileges")
	}
	controller, root := openExplorerProject(t)
	outside := filepath.Join(t.TempDir(), "secret.md")
	if err := os.WriteFile(outside, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "linked.md")); err != nil {
		t.Fatal(err)
	}

	if err := controller.OpenDocument(context.Background(), "linked.md"); err == nil {
		t.Fatal("OpenDocument through external symlink succeeded, want containment error")
	}
	if document := controller.Snapshot().Document; document.Path != "" || document.Text != "" {
		t.Fatalf("rejected symlink opened Document %+v", document)
	}
}

func TestQuickOpenMatchesProjectRelativePathsAndOpensFile(t *testing.T) {
	controller, root := openExplorerProject(t)
	if err := os.Mkdir(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string]string{
		"README.md":      "root",
		"docs/Guide.md":  "guide",
		"docs/other.txt": "other",
	} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(path)), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	matches, err := controller.QuickOpen(context.Background(), "gui")
	if err != nil {
		t.Fatalf("quick open: %v", err)
	}
	if want := []string{"docs/Guide.md"}; !reflect.DeepEqual(matches, want) {
		t.Fatalf("QuickOpen = %v, want case-insensitive relative-path matches %v", matches, want)
	}
	if err := controller.OpenDocument(context.Background(), matches[0]); err != nil {
		t.Fatalf("open quick-open match: %v", err)
	}
	document := controller.Snapshot().Document
	if document.Path != "docs/Guide.md" || document.Text != "guide" || document.Dirty {
		t.Fatalf("opened Document = %+v, want docs/Guide.md from disk", document)
	}
}

func TestDeleteRequiresConfirmationAndLeavesItemOnDisk(t *testing.T) {
	controller, root := openExplorerProject(t)
	if err := os.WriteFile(filepath.Join(root, "note.md"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := controller.RefreshExplorer(context.Background()); err != nil {
		t.Fatal(err)
	}

	err := controller.Delete(context.Background(), "note.md", false)
	if !errors.Is(err, app.ErrConfirmationRequired) {
		t.Fatalf("unconfirmed Delete error = %v, want ErrConfirmationRequired", err)
	}
	if _, err := os.Stat(filepath.Join(root, "note.md")); err != nil {
		t.Fatalf("unconfirmed deletion changed disk: %v", err)
	}
}

func TestDeleteSurfacesMissingItemError(t *testing.T) {
	controller, root := openExplorerProject(t)

	err := controller.Delete(context.Background(), "missing.md", true)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Delete missing error = %v, want os.ErrNotExist", err)
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatalf("Project after failed delete = %v, err=%v; want unchanged empty root", entries, err)
	}
}

func TestConfirmedDeleteClosesAffectedDocumentAndRefreshesExplorer(t *testing.T) {
	controller, root := openExplorerProject(t)
	if err := os.Mkdir(filepath.Join(root, "old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "old", "note.md"), []byte("disk"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "keep.md"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := controller.RefreshExplorer(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "old/note.md"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved"); err != nil {
		t.Fatal(err)
	}

	if err := controller.Delete(context.Background(), "old", true); err != nil {
		t.Fatalf("confirmed recursive delete: %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, "old")); !os.IsNotExist(err) {
		t.Fatalf("deleted directory still exists or returned unexpected error: %v", err)
	}
	state := controller.Snapshot()
	if state.Document.Path != "" || state.Document.Text != "" || state.Document.Dirty {
		t.Fatalf("Document after deletion = %+v, want closed", state.Document)
	}
	if want := []app.Entry{{Path: "keep.md", Name: "keep.md"}}; !reflect.DeepEqual(state.Entries, want) {
		t.Fatalf("Explorer after deletion = %#v, want %#v", state.Entries, want)
	}
}

func TestMoveRejectsExistingDestinationWithoutChangingEitherFile(t *testing.T) {
	controller, root := openExplorerProject(t)
	for path, text := range map[string]string{"source.md": "source", "destination.md": "destination"} {
		if err := os.WriteFile(filepath.Join(root, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := controller.RefreshExplorer(context.Background()); err != nil {
		t.Fatal(err)
	}

	err := controller.Move(context.Background(), "source.md", "destination.md")
	if !errors.Is(err, os.ErrExist) {
		t.Fatalf("Move error = %v, want os.ErrExist", err)
	}
	for path, want := range map[string]string{"source.md": "source", "destination.md": "destination"} {
		contents, readErr := os.ReadFile(filepath.Join(root, path))
		if readErr != nil || string(contents) != want {
			t.Fatalf("%s after rejected move = %q, err=%v; want %q", path, contents, readErr, want)
		}
	}
}

func TestMoveDirectoryRetargetsOpenDocumentWithoutReloading(t *testing.T) {
	controller, root := openExplorerProject(t)
	if err := os.MkdirAll(filepath.Join(root, "old", "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "archive"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "old", "nested", "note.md"), []byte("disk"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := controller.RefreshExplorer(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "old/nested/note.md"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved"); err != nil {
		t.Fatal(err)
	}

	if err := controller.Move(context.Background(), "old", "archive/new"); err != nil {
		t.Fatalf("move directory: %v", err)
	}

	document := controller.Snapshot().Document
	if document.Path != "archive/new/nested/note.md" || document.Text != "unsaved" || !document.Dirty {
		t.Fatalf("Document after move = %+v, want retargeted unsaved editor", document)
	}
	contents, err := os.ReadFile(filepath.Join(root, "archive", "new", "nested", "note.md"))
	if err != nil || string(contents) != "disk" {
		t.Fatalf("moved file contents = %q, err=%v; want disk", contents, err)
	}
}

func TestSaveAfterDirectoryRenameWritesRetargetedDocument(t *testing.T) {
	controller, root := openExplorerProject(t)
	if err := os.Mkdir(filepath.Join(root, "old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "old", "note.md"), []byte("disk"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := controller.RefreshExplorer(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "old/note.md"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("edited"); err != nil {
		t.Fatal(err)
	}
	if err := controller.Rename(context.Background(), "old", "new"); err != nil {
		t.Fatal(err)
	}

	if err := controller.SaveDocument(context.Background()); err != nil {
		t.Fatalf("save retargeted Document: %v", err)
	}

	contents, err := os.ReadFile(filepath.Join(root, "new", "note.md"))
	if err != nil || string(contents) != "edited" {
		t.Fatalf("retargeted save contents = %q, err=%v; want edited", contents, err)
	}
	if controller.Snapshot().Document.Dirty {
		t.Fatal("retargeted save left Document dirty")
	}
}

func TestRenameRejectsExistingDestination(t *testing.T) {
	controller, root := openExplorerProject(t)
	for path, text := range map[string]string{"source.md": "source", "destination.md": "destination"} {
		if err := os.WriteFile(filepath.Join(root, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := controller.RefreshExplorer(context.Background()); err != nil {
		t.Fatal(err)
	}

	err := controller.Rename(context.Background(), "source.md", "destination.md")
	if !errors.Is(err, os.ErrExist) {
		t.Fatalf("Rename error = %v, want os.ErrExist", err)
	}
	contents, readErr := os.ReadFile(filepath.Join(root, "destination.md"))
	if readErr != nil || string(contents) != "destination" {
		t.Fatalf("destination after rejected rename = %q, err=%v", contents, readErr)
	}
}

func TestRenameDirectoryRetargetsOpenDocumentWithoutLosingEdits(t *testing.T) {
	controller, root := openExplorerProject(t)
	if err := os.MkdirAll(filepath.Join(root, "old", "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "old", "nested", "note.md"), []byte("disk"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := controller.RefreshExplorer(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "old/nested/note.md"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved"); err != nil {
		t.Fatal(err)
	}

	if err := controller.Rename(context.Background(), "old", "new"); err != nil {
		t.Fatalf("rename directory: %v", err)
	}

	contents, err := os.ReadFile(filepath.Join(root, "new", "nested", "note.md"))
	if err != nil || string(contents) != "disk" {
		t.Fatalf("renamed file contents = %q, err=%v; want disk", contents, err)
	}
	if _, err := os.Stat(filepath.Join(root, "old")); !os.IsNotExist(err) {
		t.Fatalf("old directory still exists or returned unexpected error: %v", err)
	}
	document := controller.Snapshot().Document
	if document.Path != "new/nested/note.md" || document.Text != "unsaved" || !document.Dirty {
		t.Fatalf("Document after rename = %+v, want retargeted unsaved editor", document)
	}
	if got := controller.Snapshot().Entries[0].Path; got != "new" {
		t.Fatalf("Explorer root entry = %q, want new", got)
	}
}

func TestCreateFileRejectsSymlinkedParentOutsideProject(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks may require elevated Windows privileges")
	}
	controller, root := openExplorerProject(t)
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}

	if err := controller.CreateFile(context.Background(), "linked/escaped.md"); err == nil {
		t.Fatal("CreateFile through external symlink succeeded, want containment error")
	}
	if _, err := os.Stat(filepath.Join(outside, "escaped.md")); !os.IsNotExist(err) {
		t.Fatalf("external file exists or returned unexpected error: %v", err)
	}
}

func TestCreateDirectoryAddsDirectoryToExplorer(t *testing.T) {
	controller, root := openExplorerProject(t)

	if err := controller.CreateDirectory(context.Background(), "docs"); err != nil {
		t.Fatalf("create directory: %v", err)
	}

	info, err := os.Stat(filepath.Join(root, "docs"))
	if err != nil || !info.IsDir() {
		t.Fatalf("created directory info = %v, err=%v", info, err)
	}
	want := []app.Entry{{Path: "docs", Name: "docs", Directory: true, Children: []app.Entry{}}}
	if !reflect.DeepEqual(controller.Snapshot().Entries, want) {
		t.Fatalf("Explorer = %#v, want %#v", controller.Snapshot().Entries, want)
	}
}

func openExplorerProject(t *testing.T) (*app.Controller, string) {
	t.Helper()
	root := t.TempDir()
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatalf("open Project: %v", err)
	}
	return controller, root
}
