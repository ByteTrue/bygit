package desktop

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func TestWorktreesPanelAddsOpensAndRemovesRealWorktree(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "repo")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "init")
	desktopGit(t, root, "config", "user.name", "bygit tests")
	desktopGit(t, root, "config", "user.email", "tests@example.invalid")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	desktopGit(t, root, "branch", "feature")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	var opened []string
	shell.SetProjectWindowOpener(func(path string) { opened = append(opened, path) })
	removeConfirmed := false
	shell.confirmWorktreeRemove = func(app.WorktreeRemoveConfirmation) (bool, error) { return removeConfirmed, nil }

	tt := ui.NewTester(shell.view, 1500, 1000)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.CurrentBranch != "" })
	tt.Frame()
	if err := tt.Click("Worktrees"); err != nil {
		t.Fatalf("Worktrees toggle is missing: %v; texts=%v", err, tt.Texts())
	}
	tt.Frame()

	target := filepath.Join(parent, "feature-wt")
	if err := tt.Click("Worktree path"); err != nil {
		t.Fatalf("Worktree path input is missing: %v; texts=%v", err, tt.Texts())
	}
	tt.Type(target)
	if err := tt.Click("Worktree branch"); err != nil {
		t.Fatalf("Worktree branch input is missing: %v; texts=%v", err, tt.Texts())
	}
	tt.Type("feature")
	if err := tt.Click("Add Worktree"); err != nil {
		t.Fatalf("Add Worktree is missing: %v; texts=%v", err, tt.Texts())
	}

	if _, err := os.Stat(filepath.Join(target, "note.txt")); err != nil {
		t.Fatalf("added worktree is not a real checkout: %v", err)
	}
	if len(opened) != 1 {
		t.Fatalf("opened Project windows = %v, want the new worktree", opened)
	}
	resolvedTarget, err := filepath.EvalSymlinks(target)
	if err != nil {
		t.Fatal(err)
	}
	if opened[0] != resolvedTarget {
		t.Fatalf("opened Project = %q, want %q", opened[0], resolvedTarget)
	}
	if len(shell.worktrees) != 2 {
		t.Fatalf("worktrees = %+v, want main and feature", shell.worktrees)
	}

	tt.Frame()
	if err := tt.Click("Worktree feature"); err != nil {
		t.Fatalf("worktree row is missing: %v; texts=%v", err, tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("Remove Worktree"); err != nil {
		t.Fatalf("Remove Worktree is missing: %v; texts=%v", err, tt.Texts())
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("cancel confirmation removed the worktree: %v", err)
	}

	removeConfirmed = true
	tt.Frame()
	if err := tt.Click("Remove Worktree"); err != nil {
		t.Fatalf("Remove Worktree after cancel is missing: %v; texts=%v", err, tt.Texts())
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("confirmed removal left the worktree behind: %v", err)
	}
	if len(shell.worktrees) != 1 {
		t.Fatalf("worktrees after removal = %+v, want only main", shell.worktrees)
	}
	desktopGit(t, root, "show-ref", "--verify", "refs/heads/feature")
}
