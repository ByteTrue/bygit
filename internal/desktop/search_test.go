package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func newSearchTestShell(t *testing.T, files map[string]string) (*shell, *app.Controller, string) {
	t.Helper()
	root := t.TempDir()
	for path, contents := range files {
		fullPath := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	t.Cleanup(func() { _ = controller.Close() })
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.openProject(root)
	return shell, controller, root
}

func TestProjectSearchShowsRealMatchesAndSelectsTheClickedMatch(t *testing.T) {
	shell, controller, _ := newSearchTestShell(t, map[string]string{
		"note.txt":  "zero\n猫 cat cat",
		"other.txt": "cat",
	})
	if err := os.WriteFile(filepath.Join(controller.Snapshot().Project.Root, "binary.dat"), []byte{0xff, 0xfe}, 0o644); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(shell.view, 1100, 700)
	tt.Frame()
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Search query"); err != nil {
		t.Fatal(err)
	}
	tt.Type("cat")
	tt.Frame()
	if err := tt.Click("Find"); err != nil {
		t.Fatal(err)
	}
	wants := []string{"note.txt:2:3", "other.txt:1:1", "binary.dat", "non-UTF-8"}
	deadline := time.Now().Add(10 * time.Second)
	for {
		tt.Frame()
		ready := true
		for _, want := range wants {
			ready = ready && tt.HasText(want)
		}
		if ready {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("search results did not settle (query %q, status %q): %v", shell.searchQuery, shell.searchStatus, tt.Texts())
		}
		time.Sleep(10 * time.Millisecond)
	}

	if err := tt.Click("note.txt:2:3"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return state.Document.Path == "note.txt" })
	tt.Frame()
	if shell.editor == nil || shell.editor.SelectedText() != "cat" {
		t.Fatalf("clicked result selection = %q, want cat", shell.editor.SelectedText())
	}
}

func TestProjectReplaceKeepsDirtyOpenMatchUnsavedUntilManualSave(t *testing.T) {
	shell, controller, root := newSearchTestShell(t, map[string]string{
		"note.txt":  "original cat",
		"clean.txt": "cat",
	})
	tt := ui.NewTester(shell.view, 1100, 700)
	tt.Frame()
	if err := tt.Click("note.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.ClickAt(600, 150)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("keep cat")
	tt.Frame()
	if document := controller.Snapshot().Document; document.Text != "keep cat" || !document.Dirty {
		t.Fatalf("test edit did not reach controller: %#v", document)
	}
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	shell.searchQuery, shell.searchReplacement = "cat", "dog"
	if err := tt.Click("Replace All in Project"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if document := controller.Snapshot().Document; document.Text != "keep dog" || !document.Dirty {
		t.Fatalf("dirty Project replacement = %#v", document)
	}
	if contents, err := os.ReadFile(filepath.Join(root, "note.txt")); err != nil || string(contents) != "original cat" {
		t.Fatalf("dirty file saved by Project replacement: %q, %v", contents, err)
	}
	if contents, err := os.ReadFile(filepath.Join(root, "clean.txt")); err != nil || string(contents) != "dog" {
		t.Fatalf("clean file was not replaced: %q, %v", contents, err)
	}
	if !tt.HasText("1 unsaved") {
		t.Fatalf("Project replacement summary does not explain unsaved file: %v", tt.Texts())
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if contents, err := os.ReadFile(filepath.Join(root, "note.txt")); err != nil || string(contents) != "keep dog" {
		t.Fatalf("manual Save = %q, %v", contents, err)
	}
}

func TestFindInFileUsesUnsavedTextAndSelectsMatch(t *testing.T) {
	shell, controller, _ := newSearchTestShell(t, map[string]string{"note.txt": "cat cat", "other.txt": "cat"})
	tt := ui.NewTester(shell.view, 1100, 700)
	tt.Frame()
	if err := tt.Click("note.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.ClickAt(600, 150)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("cat unsaved cat")
	tt.Frame()
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	shell.searchQuery = "cat"
	if err := tt.Click("Find in File"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("other.txt:1:1") {
		t.Fatal("current-file find showed Project-only matches")
	}
	if err := tt.Click("note.txt:1:13"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if shell.editor == nil || shell.editor.SelectedText() != "cat" {
		t.Fatal("current-file match was not selected")
	}
	if got := controller.Snapshot().Document.Text; got != "cat unsaved cat" {
		t.Fatalf("find changed unsaved text: %q", got)
	}
}

func TestDeferredReplacementRefreshCannotBeOverwrittenByOldEditor(t *testing.T) {
	shell, controller, _ := newSearchTestShell(t, map[string]string{"note.txt": "cat cat"})
	var pending []func()
	shell.update = func(fn func()) { pending = append(pending, fn) }
	tt := ui.NewTester(shell.view, 1100, 700)
	tt.Frame()
	if err := tt.Click("note.txt"); err != nil {
		t.Fatal(err)
	}
	for _, update := range pending {
		update()
	}
	pending = nil
	tt.Frame()
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	shell.searchQuery, shell.searchReplacement = "cat", "dog"
	if err := tt.Click("Replace All in File"); err != nil {
		t.Fatal(err)
	}
	for _, update := range pending {
		update()
	}
	tt.Frame()
	if got := controller.Snapshot().Document.Text; got != "dog dog" {
		t.Fatalf("old editor overwrote completed replacement: %q", got)
	}
}

func TestSearchPanelReplaceControlsShareTheUnsavedControllerDocument(t *testing.T) {
	shell, controller, root := newSearchTestShell(t, map[string]string{
		"note.txt":  "cat cat",
		"clean.txt": "cat",
	})
	tt := ui.NewTester(shell.view, 1100, 700)
	tt.Frame()
	if err := tt.Click("note.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Search query"); err != nil {
		t.Fatal(err)
	}
	tt.Type("cat")
	if err := tt.Click("Replacement"); err != nil {
		t.Fatal(err)
	}
	tt.Type("dog")

	if err := tt.Click("Replace Next"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := controller.Snapshot().Document.Text; got != "dog cat" {
		t.Fatalf("Replace Next text = %q", got)
	}
	if contents, err := os.ReadFile(filepath.Join(root, "note.txt")); err != nil || string(contents) != "cat cat" {
		t.Fatalf("Replace Next saved early: %q, %v", contents, err)
	}
	if err := tt.Click("Replace All in File"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := controller.Snapshot().Document.Text; got != "dog dog" {
		t.Fatalf("Replace All in File text = %q", got)
	}
	if shell.editor.Buffer.String() != "dog dog" {
		t.Fatalf("editor did not refresh after controller replacement: %q", shell.editor.Buffer.String())
	}

	if err := tt.Click("Replace All in Project"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if contents, err := os.ReadFile(filepath.Join(root, "clean.txt")); err != nil || string(contents) != "dog" {
		t.Fatalf("clean Project file = %q, %v", contents, err)
	}
	if contents, err := os.ReadFile(filepath.Join(root, "note.txt")); err != nil || string(contents) != "cat cat" {
		t.Fatalf("dirty Project file was saved: %q, %v", contents, err)
	}
	if !controller.Snapshot().Document.Dirty {
		t.Fatal("Project replacement lost dirty state")
	}
	if !tt.HasText("0 unsaved") {
		t.Fatalf("Project replacement summary is missing: %v", tt.Texts())
	}

	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(filepath.Join(root, "note.txt"))
	if err != nil || string(contents) != "dog dog" {
		t.Fatalf("manual Save after replacement = %q, %v", contents, err)
	}
	if strings.TrimSpace(shell.err) != "" {
		t.Fatalf("unexpected shell error: %s", shell.err)
	}
}
