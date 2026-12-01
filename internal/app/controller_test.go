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

	controller := app.NewControllerWithStateDir(t.TempDir())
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
	controller := app.NewControllerWithStateDir(t.TempDir())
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
	controller := app.NewControllerWithStateDir(t.TempDir())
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
	controller := app.NewControllerWithStateDir(t.TempDir())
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
	controller := app.NewControllerWithStateDir(t.TempDir())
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
	controller := app.NewControllerWithStateDir(t.TempDir())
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
func TestTabsKeepIndependentUnsavedTextWhenSwitching(t *testing.T) {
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
	if err := controller.OpenDocument(context.Background(), "a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("alpha draft"); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "b.txt"); err != nil {
		t.Fatal(err)
	}

	state := controller.Snapshot()
	if len(state.Documents) != 2 || state.Document.Path != "b.txt" {
		t.Fatalf("open tabs = %+v, active = %+v", state.Documents, state.Document)
	}
	if state.Documents[0].Text != "alpha draft" || !state.Documents[0].Dirty {
		t.Fatalf("first tab lost its unsaved text: %+v", state.Documents[0])
	}
	if err := controller.SelectDocument("a.txt"); err != nil {
		t.Fatalf("switch tab: %v", err)
	}
	if got := controller.Snapshot().Document; got.Text != "alpha draft" || !got.Dirty {
		t.Fatalf("switched tab = %+v, want preserved draft", got)
	}
}
func TestDirtyTabCloseRequiresConfirmationAndCanSave(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("draft"); err != nil {
		t.Fatal(err)
	}

	closed, err := controller.RequestCloseDocument("note.txt")
	if err != nil {
		t.Fatal(err)
	}
	if closed || controller.Snapshot().CloseRequest == nil {
		t.Fatalf("dirty close = %v, confirmation = %+v", closed, controller.Snapshot().CloseRequest)
	}
	if err := controller.ResolveClose(app.CloseCancel); err != nil {
		t.Fatal(err)
	}
	if len(controller.Snapshot().Documents) != 1 || !controller.Snapshot().Document.Dirty {
		t.Fatal("canceling close discarded the dirty tab")
	}

	if _, err := controller.RequestCloseDocument("note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.ResolveClose(app.CloseSave); err != nil {
		t.Fatalf("confirm Save and close: %v", err)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "draft" || len(controller.Snapshot().Documents) != 0 {
		t.Fatalf("confirmed close saved %q with tabs %+v", contents, controller.Snapshot().Documents)
	}
}
func TestDirtyWindowCloseConfirmsAndSavesAllTabs(t *testing.T) {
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
		if err := controller.EditDocument(name + " draft"); err != nil {
			t.Fatal(err)
		}
	}

	closed, err := controller.RequestCloseWindow()
	if err != nil || closed {
		t.Fatalf("dirty window close = %v, %v", closed, err)
	}
	request := controller.Snapshot().CloseRequest
	if request == nil || request.Scope != app.CloseWindowScope || len(request.Paths) != 2 {
		t.Fatalf("window confirmation = %+v", request)
	}
	if err := controller.ResolveClose(app.CloseCancel); err != nil {
		t.Fatal(err)
	}
	if controller.Snapshot().CloseRequest != nil {
		t.Fatal("cancel did not clear window confirmation")
	}

	if _, err := controller.RequestCloseWindow(); err != nil {
		t.Fatal(err)
	}
	if err := controller.ResolveClose(app.CloseSave); err != nil {
		t.Fatalf("Save All: %v", err)
	}
	for name, want := range map[string]string{"a.txt": "a.txt draft", "b.txt": "b.txt draft"} {
		contents, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(contents) != want {
			t.Fatalf("%s = %q, want %q", name, contents, want)
		}
	}
	for _, document := range controller.Snapshot().Documents {
		if document.Dirty {
			t.Fatalf("Save All left %s dirty", document.Path)
		}
	}
	closed, err = controller.RequestCloseWindow()
	if err != nil || !closed {
		t.Fatalf("clean window close = %v, %v", closed, err)
	}
}
func TestProjectSessionRestoresTabsSidebarAndWindowFromDisk(t *testing.T) {
	stateDir := t.TempDir()
	first := t.TempDir()
	second := t.TempDir()
	for _, root := range []string{first, second} {
		for _, name := range []string{"a.txt", "b.txt"} {
			if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), first); err != nil {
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
	if err := controller.SetSidebar(app.SidebarSourceControl); err != nil {
		t.Fatal(err)
	}
	wantWindow := app.WindowState{X: 40, Y: 50, Width: 1024, Height: 720, Maximized: true}
	if err := controller.UpdateWindowState(wantWindow); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenProject(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	if got := controller.Snapshot(); got.Sidebar != app.SidebarExplorer || len(got.Documents) != 0 {
		t.Fatalf("first opening of second Project retained prior state: %+v", got)
	}

	restarted := app.NewControllerWithStateDir(stateDir)
	if err := restarted.OpenProject(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	state := restarted.Snapshot()
	if len(state.Documents) != 2 || state.Documents[0].Path != "a.txt" || state.Documents[1].Path != "b.txt" || state.Document.Path != "a.txt" {
		t.Fatalf("restored tabs = %+v, active = %+v", state.Documents, state.Document)
	}
	if state.Sidebar != app.SidebarSourceControl {
		t.Fatalf("restored sidebar = %q", state.Sidebar)
	}
	if state.Window != wantWindow {
		t.Fatalf("restored window = %+v, want %+v", state.Window, wantWindow)
	}
}
func TestCrashRecoveryKeepsUnsavedTextOutsideOriginalFile(t *testing.T) {
	stateDir := t.TempDir()
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved 中文 🚀"); err != nil {
		t.Fatal(err)
	}

	restarted := app.NewControllerWithStateDir(stateDir)
	if err := restarted.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "original" {
		t.Fatalf("recovery silently overwrote original: %q", contents)
	}
	state := restarted.Snapshot()
	if state.Document.Text != "original" || state.Document.Dirty {
		t.Fatalf("restarted document = %+v, want clean disk contents", state.Document)
	}
	if len(state.Recoveries) != 1 {
		t.Fatalf("recoveries = %+v, want one", state.Recoveries)
	}
	recovery := state.Recoveries[0]
	if recovery.Path != "note.txt" || recovery.OriginalText != "original" || recovery.RecoveredText != "unsaved 中文 🚀" {
		t.Fatalf("recovery comparison = %+v", recovery)
	}
}
func TestRecoveryCanBeRestoredToEditorWithoutOverwritingOriginal(t *testing.T) {
	stateDir := t.TempDir()
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("recovered draft"); err != nil {
		t.Fatal(err)
	}
	restarted := app.NewControllerWithStateDir(stateDir)
	if err := restarted.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	if err := restarted.RestoreRecovery("note.txt"); err != nil {
		t.Fatalf("restore recovery: %v", err)
	}
	state := restarted.Snapshot()
	if state.Document.Text != "recovered draft" || !state.Document.Dirty || len(state.Recoveries) != 0 {
		t.Fatalf("restored state = %+v, recoveries = %+v", state.Document, state.Recoveries)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "original" {
		t.Fatalf("Restore Recovery wrote the original before Save: %q", contents)
	}
	if err := restarted.SaveDocument(context.Background()); err != nil {
		t.Fatal(err)
	}
	contents, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "recovered draft" {
		t.Fatalf("manual Save after recovery = %q", contents)
	}
}
func TestRecoveryCanBeExplicitlyDiscarded(t *testing.T) {
	stateDir := t.TempDir()
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unwanted draft"); err != nil {
		t.Fatal(err)
	}
	restarted := app.NewControllerWithStateDir(stateDir)
	if err := restarted.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	if err := restarted.DiscardRecovery("note.txt"); err != nil {
		t.Fatalf("discard recovery: %v", err)
	}
	if got := restarted.Snapshot(); len(got.Recoveries) != 0 || got.Document.Text != "original" || got.Document.Dirty {
		t.Fatalf("discard changed the original document or retained recovery: %+v", got)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "original" {
		t.Fatalf("Discard Recovery wrote original: %q", contents)
	}
	restarted = app.NewControllerWithStateDir(stateDir)
	if err := restarted.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if len(restarted.Snapshot().Recoveries) != 0 {
		t.Fatal("discarded recovery returned after restart")
	}
}
func TestConfirmedDiscardCloseDoesNotLeaveRecovery(t *testing.T) {
	stateDir := t.TempDir()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("discard me"); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.RequestCloseDocument("note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.ResolveClose(app.CloseDiscard); err != nil {
		t.Fatal(err)
	}

	restarted := app.NewControllerWithStateDir(stateDir)
	if err := restarted.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if len(restarted.Snapshot().Recoveries) != 0 {
		t.Fatal("explicit Don't Save left crash recovery behind")
	}
}
