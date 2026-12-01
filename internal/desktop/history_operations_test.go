package desktop

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func TestSourceControlCherryPickConflictWorkflowUsesSharedController(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		desktopGit(t, root, args...)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	main := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current"))
	desktopGit(t, root, "checkout", "-b", "pick")
	if err := os.WriteFile(filepath.Join(root, "pick.txt"), []byte("picked\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "pick.txt")
	desktopGit(t, root, "commit", "-m", "pick version")
	pickHead := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	desktopGit(t, root, "checkout", main)
	desktopGit(t, root, "checkout", "-b", "conflict")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("conflict\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "commit", "-am", "conflict version")
	conflictHead := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	desktopGit(t, root, "checkout", main)
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "commit", "-am", "main version")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1500, 900)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.CurrentBranch == main })
	tt.Frame()
	if err := tt.Click("Cherry-pick commit"); err != nil {
		t.Fatalf("cherry-pick revision input is missing: %v", tt.Texts())
	}
	tt.Type(pickHead)
	if err := tt.Click("Cherry Pick"); err != nil {
		t.Fatalf("Cherry Pick button is missing: %v", tt.Texts())
	}
	if got := strings.TrimSpace(desktopGit(t, root, "log", "-1", "--format=%s")); got != "pick version" {
		t.Fatalf("UI cherry-pick subject = %q", got)
	}

	tt.Frame()
	if err := tt.Click("Cherry-pick commit"); err != nil {
		t.Fatal(err)
	}
	tt.Type(conflictHead)
	if err := tt.Click("Cherry Pick"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Cherry-pick paused: conflict version") || !tt.HasText("Continue Cherry-pick") || !tt.HasText("Skip Cherry-pick") || !tt.HasText("Abort Cherry-pick") {
		t.Fatalf("paused cherry-pick controls are missing: %v; revision=%q err=%q notification=%+v head=%q", tt.Texts(), shell.cherryPickRevision, shell.err, controller.Snapshot().Notification, desktopGit(t, root, "log", "-1", "--format=%s"))
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("resolved from UI\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && len(state.Changes) == 1 })
	tt.Frame()
	if err := tt.Click("note.txt"); err != nil {
		t.Fatalf("conflict selection is missing: %v", tt.Texts())
	}
	waitDesktopState(t, controller, func(state app.State) bool { return state.Selected != nil && state.Diff != nil })
	tt.Frame()
	if err := tt.Click("Stage"); err != nil {
		t.Fatalf("conflict Stage is missing: %v", tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("Continue Cherry-pick"); err != nil {
		t.Fatalf("Continue Cherry-pick is missing: %v", tt.Texts())
	}
	state := controller.SourceControlState()
	if state.Operation != nil || len(state.Changes) != 0 {
		t.Fatalf("UI continued cherry-pick state = operation %+v, changes %+v", state.Operation, state.Changes)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "log", "-1", "--format=%s")); got != "conflict version" {
		t.Fatalf("UI continued cherry-pick subject = %q", got)
	}
	if contents, err := os.ReadFile(filepath.Join(root, "note.txt")); err != nil || string(contents) != "resolved from UI\n" {
		t.Fatalf("UI continued note = %q, %v", contents, err)
	}
}

func TestSourceControlRebaseConfirmationUsesSharedController(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		desktopGit(t, root, args...)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	main := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current"))
	desktopGit(t, root, "checkout", "-b", "feature")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("feature\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "commit", "-am", "feature version")
	featureHead := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	desktopGit(t, root, "checkout", main)
	if err := os.WriteFile(filepath.Join(root, "main.txt"), []byte("main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "main.txt")
	desktopGit(t, root, "commit", "-m", "main version")
	mainHead := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	desktopGit(t, root, "checkout", "feature")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	allowRebase := false
	shell.confirmRebase = func(app.RebaseConfirmation) (bool, error) { return allowRebase, nil }
	tt := ui.NewTester(shell.view, 1500, 900)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.CurrentBranch == "feature" })
	tt.Frame()
	if err := tt.Click("Rebase onto"); err != nil {
		t.Fatalf("rebase target input is missing: %v", tt.Texts())
	}
	tt.Type(main)
	if err := tt.Click("Rebase"); err != nil {
		t.Fatalf("Rebase button is missing: %v", tt.Texts())
	}
	if got := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD")); got != featureHead {
		t.Fatalf("cancelled UI rebase changed HEAD to %s", got)
	}
	allowRebase = true
	if err := tt.Click("Rebase"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD^")); got != mainHead {
		t.Fatalf("confirmed UI rebase parent = %s, want %s", got, mainHead)
	}
	if got := controller.SourceControlState().CurrentBranch; got != "feature" {
		t.Fatalf("UI rebase refreshed branch to %q", got)
	}
}
