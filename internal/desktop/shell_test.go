package desktop

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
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

func TestSourceControlShowsRealChangesAndDiffControls(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("old text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "base"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("new text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 1 })
	tt.Frame()
	if !tt.HasText("Working Tree") || !tt.HasText("note.txt") {
		t.Fatalf("change list missing real Git change: %v", tt.Texts())
	}
	if err := tt.Click("note.txt"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool { return !s.DiffLoading && s.Diff != nil })
	tt.Frame()
	for _, label := range []string{"Split", "Inline", "Ignore whitespace", "Expand context"} {
		if !tt.HasText(label) {
			t.Fatalf("Diff View lacks %q control: %v", label, tt.Texts())
		}
	}
	if err := tt.Click("Inline"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := controller.Snapshot().Diff.Layout; got != app.Inline {
		t.Fatalf("layout = %v, want Inline", got)
	}
	if err := tt.Click("Stage"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool {
		return s.Selected != nil && s.Selected.Area == app.Staged && s.Diff != nil && s.Diff.Area == app.Staged && !s.DiffLoading
	})
	if got := desktopGit(t, root, "show", ":note.txt"); got != "new text\n" {
		t.Fatalf("Stage wrote index %q", got)
	}
	tt.Frame()
	if err := tt.Click("Unstage"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool {
		return s.Selected != nil && s.Selected.Area == app.WorkingTree && s.Diff != nil && s.Diff.Area == app.WorkingTree && !s.DiffLoading
	})
	if got := desktopGit(t, root, "show", ":note.txt"); got != "old text\n" {
		t.Fatalf("Unstage wrote index %q", got)
	}
	if contents, err := os.ReadFile(filepath.Join(root, "note.txt")); err != nil || string(contents) != "new text\n" {
		t.Fatalf("Unstage changed working text %q, %v", contents, err)
	}
}

func waitDesktopState(t *testing.T, controller *app.Controller, predicate func(app.State) bool) app.State {
	t.Helper()
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	for {
		state := controller.Snapshot()
		if predicate(state) {
			return state
		}
		select {
		case <-controller.Updates():
		case <-deadline.C:
			t.Fatalf("timed out waiting for desktop state: %#v", state)
		}
	}
}
func TestSourceControlDiffEditsAndSavesThroughController(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("old text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "base"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	if err := os.WriteFile(path, []byte("new text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 1 })
	tt.Frame()
	if err := tt.Click("note.txt"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool { return !s.DiffLoading && s.Diff != nil })
	tt.Frame()
	if shell.diff == nil || !shell.diff.Editable || shell.diff.New == nil || shell.diff.New.String() != "new text\n" {
		t.Fatalf("native diff is not backed by editable full text: %#v", shell.diff)
	}
	shell.diff.New.Edit(editor.Edit{Start: 0, End: 0, Text: "human "})
	tt.Frame()
	state := controller.Snapshot()
	want := shell.diff.New.String()
	if want == "new text\n" || state.Document.Text != want || !state.Document.Dirty || state.Diff == nil || !state.Diff.Dirty {
		t.Fatalf("native edit did not reach shared controller: buffer=%q document=%+v", want, state.Document)
	}
	if contents, err := os.ReadFile(path); err != nil || string(contents) != "new text\n" {
		t.Fatalf("editing wrote disk before Save: %q, %v", contents, err)
	}
	if err := tt.Click("Save Diff"); err != nil {
		t.Fatal(err)
	}
	if contents, err := os.ReadFile(path); err != nil || string(contents) != want {
		t.Fatalf("Save Diff wrote %q, want %q, %v", contents, want, err)
	}
}
func desktopGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, output)
	}
	return string(output)
}
func TestSourceControlLongDiffKeepsLayoutScrollAndUnsavedTextPerFile(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		var base strings.Builder
		for line := 1; line <= 240; line++ {
			fmt.Fprintf(&base, "%s line %03d\n", name, line)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(base.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "base"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		path := filepath.Join(root, name)
		contents, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		changed := strings.Replace(string(contents), "line 120", "changed 120", 1)
		if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	controller := app.NewController()
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1600, 900)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 2 })
	tt.Frame()
	selectDiff := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		waitDesktopState(t, controller, func(s app.State) bool {
			return s.Diff != nil && s.Diff.Path == name && !s.DiffLoading
		})
		tt.Frame()
	}
	selectDiff("a.txt")
	if err := tt.Click("Expand context"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool { return s.Diff != nil && s.Diff.ContextLines > 3 && !s.DiffLoading })
	tt.Frame()
	aState := shell.diff
	if got := aState.New.String(); len(got) < 3000 || !strings.Contains(got, "a.txt line 240\n") {
		t.Fatalf("long diff is truncated: %d bytes", len(got))
	}
	aState.SplitPercent = 0.63
	aState.SetScrollY(1200)
	tt.Frame()
	if aState.ScrollY() <= 0 {
		t.Fatal("long diff did not scroll to its hunk")
	}
	if err := tt.Click("Inline"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if shell.diff != aState || aState.Layout != editor.DiffUnified || aState.SplitPercent != 0.63 {
		t.Fatal("layout changed the per-file diff state")
	}
	selectDiff("b.txt")
	if shell.diff == aState || !strings.Contains(shell.diff.New.String(), "b.txt line 240\n") {
		t.Fatal("second file did not receive independent full diff state")
	}
	selectDiff("a.txt")
	if shell.diff != aState || aState.Layout != editor.DiffUnified || aState.SplitPercent != 0.63 {
		t.Fatal("returning to a file lost its layout state")
	}
	shell.diff.New.Edit(editor.Edit{Text: "precious "})
	tt.Frame()
	if state := controller.Snapshot(); !state.Document.Dirty || !strings.HasPrefix(state.Document.Text, "precious ") {
		t.Fatalf("MyGo edit did not reach controller: %+v", state.Document)
	}
	selectDiff("b.txt")
	selectDiff("a.txt")
	if !strings.HasPrefix(shell.diff.New.String(), "precious ") || !strings.Contains(shell.diff.New.String(), "a.txt line 240\n") {
		t.Fatal("returning to a file lost its unsaved long-diff text")
	}
	contents, err := os.ReadFile(filepath.Join(root, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(string(contents), "precious ") {
		t.Fatal("viewing or switching files wrote an unsaved draft to disk")
	}
}
