package desktop

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func initDesktopWorktreeRepo(t *testing.T) (parent, root string) {
	t.Helper()
	parent = t.TempDir()
	root = filepath.Join(parent, "repo")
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
	return parent, root
}

func TestWorktreesPanelForceRemoveRequiresTwoConfirmations(t *testing.T) {
	parent, root := initDesktopWorktreeRepo(t)
	target := filepath.Join(parent, "feature-wt")
	desktopGit(t, root, "worktree", "add", target, "feature")
	if err := os.WriteFile(filepath.Join(target, "note.txt"), []byte("uncommitted\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "untracked.txt"), []byte("untracked\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	firstConfirmed := false
	finalConfirmed := false
	firstCalls := 0
	finalCalls := 0
	var firstConfirmation app.WorktreeRemoveConfirmation
	shell.confirmWorktreeForceRemove = func(confirmation app.WorktreeRemoveConfirmation) (bool, error) {
		firstCalls++
		firstConfirmation = confirmation
		return firstConfirmed, nil
	}
	shell.confirmWorktreeForceRemoveFinal = func(app.WorktreeRemoveConfirmation) (bool, error) {
		finalCalls++
		return finalConfirmed, nil
	}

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
	if err := tt.Click("Worktree feature"); err != nil {
		t.Fatalf("worktree row is missing: %v; texts=%v", err, tt.Texts())
	}
	tt.Frame()

	if err := tt.Click("Force Remove Worktree"); err != nil {
		t.Fatalf("Force Remove Worktree is missing: %v; texts=%v", err, tt.Texts())
	}
	if firstCalls != 1 || finalCalls != 0 {
		t.Fatalf("calls after first cancel = first %d, final %d; want 1, 0", firstCalls, finalCalls)
	}
	if !firstConfirmation.Force || firstConfirmation.Impact == "" {
		t.Fatalf("force confirmation = %+v", firstConfirmation)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("first cancel removed the worktree: %v", err)
	}

	firstConfirmed = true
	if err := tt.Click("Force Remove Worktree"); err != nil {
		t.Fatal(err)
	}
	if firstCalls != 2 || finalCalls != 1 {
		t.Fatalf("calls after final cancel = first %d, final %d; want 2, 1", firstCalls, finalCalls)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("final cancel removed the worktree: %v", err)
	}

	finalConfirmed = true
	if err := tt.Click("Force Remove Worktree"); err != nil {
		t.Fatal(err)
	}
	if firstCalls != 3 || finalCalls != 2 {
		t.Fatalf("calls after confirmation = first %d, final %d; want 3, 2", firstCalls, finalCalls)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("force removal left the worktree behind: %v", err)
	}
	if len(shell.worktrees) != 1 {
		t.Fatalf("worktrees after force removal = %+v, want only main", shell.worktrees)
	}
	desktopGit(t, root, "show-ref", "--verify", "refs/heads/feature")
}

func TestWorktreesPanelMigratesRealChangesToSelectedWorktree(t *testing.T) {
	parent, root := initDesktopWorktreeRepo(t)
	target := filepath.Join(parent, "feature-wt")
	desktopGit(t, root, "worktree", "add", target, "feature")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("source note\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "source-only.txt"), []byte("source only\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	migrateConfirmed := false
	migrateCalls := 0
	shell.confirmWorktreeMigration = func(confirmation app.WorktreeMigrationConfirmation) (bool, error) {
		migrateCalls++
		if confirmation.Target == "" || confirmation.Impact == "" {
			t.Errorf("migration confirmation = %+v", confirmation)
		}
		return migrateConfirmed, nil
	}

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
	if err := tt.Click("Worktree feature"); err != nil {
		t.Fatalf("worktree row is missing: %v; texts=%v", err, tt.Texts())
	}
	tt.Frame()

	if err := tt.Click("Migrate Changes to Target"); err != nil {
		t.Fatalf("Migrate Changes to Target is missing: %v; texts=%v", err, tt.Texts())
	}
	if migrateCalls != 1 {
		t.Fatalf("migration confirmation calls = %d, want 1", migrateCalls)
	}
	if contents, err := os.ReadFile(filepath.Join(root, "source-only.txt")); err != nil || string(contents) != "source only\n" {
		t.Fatalf("cancelled migration changed the source: %q, %v", contents, err)
	}
	if status := desktopGit(t, target, "status", "--porcelain"); status != "" {
		t.Fatalf("cancelled migration changed the target: %q", status)
	}

	migrateConfirmed = true
	if err := tt.Click("Migrate Changes to Target"); err != nil {
		t.Fatal(err)
	}
	if migrateCalls != 2 {
		t.Fatalf("migration confirmation calls = %d, want 2", migrateCalls)
	}
	if status := desktopGit(t, root, "status", "--porcelain"); status != "" {
		t.Fatalf("source status after migration = %q, want clean", status)
	}
	if contents, err := os.ReadFile(filepath.Join(target, "note.txt")); err != nil || string(contents) != "source note\n" {
		t.Fatalf("target note after migration = %q, %v", contents, err)
	}
	if contents, err := os.ReadFile(filepath.Join(target, "source-only.txt")); err != nil || string(contents) != "source only\n" {
		t.Fatalf("target source-only after migration = %q, %v", contents, err)
	}
	if len(shell.worktrees) != 2 {
		t.Fatalf("worktrees after migration = %+v, want main and feature", shell.worktrees)
	}
	for _, worktree := range shell.worktrees {
		if filepath.Base(worktree.Path) == "repo" && worktree.Dirty {
			t.Fatalf("source worktree still dirty after migration: %+v", worktree)
		}
		if filepath.Base(worktree.Path) == "feature-wt" && !worktree.Dirty {
			t.Fatalf("target worktree not dirty after migration: %+v", worktree)
		}
	}
}
