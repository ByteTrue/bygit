package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
)

func TestForceRemoveWorktreeRequiresFreshConfirmationAndKeepsBranchCommit(t *testing.T) {
	parent, root := initWorktreeRepo(t)
	git(t, root, "branch", "feature")
	featurePath := filepath.Join(parent, "feature-wt")
	git(t, root, "worktree", "add", featurePath, "feature")
	writeFile(t, featurePath, "feature.txt", "committed feature work\n")
	git(t, featurePath, "add", "feature.txt")
	git(t, featurePath, "commit", "-m", "feature work")
	featureRevision := strings.TrimSpace(git(t, root, "rev-parse", "feature"))
	writeFile(t, featurePath, "note.txt", "uncommitted note\n")
	writeFile(t, featurePath, "late.txt", "first untracked file\n")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if _, err := controller.RequestRemoveWorktree(ctx, featurePath); err == nil || !strings.Contains(err.Error(), "uncommitted changes") {
		t.Fatalf("ordinary removal error = %v", err)
	}
	confirmation, err := controller.RequestForceRemoveWorktree(ctx, featurePath)
	if err != nil {
		t.Fatalf("RequestForceRemoveWorktree: %v", err)
	}
	if !confirmation.Force || !samePath(confirmation.Path, featurePath) || confirmation.Branch != "feature" {
		t.Fatalf("force confirmation = %+v", confirmation)
	}
	for _, want := range []string{"permanently discard", "late.txt", "note.txt", "commits are kept", "cannot be undone", "Cancel is the safe default"} {
		if !strings.Contains(confirmation.Impact, want) {
			t.Fatalf("force impact %q missing %q", confirmation.Impact, want)
		}
	}
	if _, err := os.Stat(featurePath); err != nil {
		t.Fatalf("force request removed the worktree: %v", err)
	}

	controller.CancelRemoveWorktree()
	if err := controller.ConfirmRemoveWorktree(ctx, confirmation); err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("confirm after cancel = %v", err)
	}
	if _, err := os.Stat(featurePath); err != nil {
		t.Fatalf("cancelled force removal changed the worktree: %v", err)
	}

	confirmation, err = controller.RequestForceRemoveWorktree(ctx, featurePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(featurePath, "late.txt")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, featurePath, "later.txt", "untracked after the request\n")
	if err := controller.ConfirmRemoveWorktree(ctx, confirmation); err == nil || !strings.Contains(err.Error(), "changed since the force removal request") {
		t.Fatalf("confirm after late path change = %v", err)
	}
	if _, err := os.Stat(featurePath); err != nil {
		t.Fatalf("late path change removed the worktree: %v", err)
	}

	confirmation, err = controller.RequestForceRemoveWorktree(ctx, featurePath)
	if err != nil {
		t.Fatal(err)
	}
	git(t, featurePath, "checkout", "--", "note.txt")
	if err := os.Remove(filepath.Join(featurePath, "later.txt")); err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmRemoveWorktree(ctx, confirmation); err == nil || !strings.Contains(err.Error(), "no longer has uncommitted changes") {
		t.Fatalf("confirm after worktree became clean = %v", err)
	}
	if _, err := os.Stat(featurePath); err != nil {
		t.Fatalf("clean late state removed the worktree: %v", err)
	}

	writeFile(t, featurePath, "note.txt", "final uncommitted note\n")
	writeFile(t, featurePath, "final.txt", "final untracked\n")
	confirmation, err = controller.RequestForceRemoveWorktree(ctx, featurePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmRemoveWorktree(ctx, confirmation); err != nil {
		t.Fatalf("ConfirmRemoveWorktree force: %v", err)
	}
	if _, err := os.Stat(featurePath); !os.IsNotExist(err) {
		t.Fatalf("worktree still exists after force removal: %v", err)
	}
	if err := controller.ConfirmRemoveWorktree(ctx, confirmation); err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("reused force confirmation = %v", err)
	}
	if revision := strings.TrimSpace(git(t, root, "rev-parse", "feature")); revision != featureRevision {
		t.Fatalf("feature revision = %q, want %q", revision, featureRevision)
	}
	if subject := strings.TrimSpace(git(t, root, "log", "-1", "--format=%s", "feature")); subject != "feature work" {
		t.Fatalf("feature commit = %q, want feature work", subject)
	}
	worktrees, err := controller.ListWorktrees(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, worktree := range worktrees {
		if samePath(worktree.Path, featurePath) {
			t.Fatalf("force-removed worktree still listed: %+v", worktree)
		}
	}
}

func TestForceRemoveWorktreeKeepsCurrentMainLockedAndMissingRules(t *testing.T) {
	parent, root := initWorktreeRepo(t)
	git(t, root, "branch", "feature")
	featurePath := filepath.Join(parent, "feature-wt")
	git(t, root, "worktree", "add", featurePath, "feature")
	git(t, root, "branch", "clean")
	cleanPath := filepath.Join(parent, "clean-wt")
	git(t, root, "worktree", "add", cleanPath, "clean")
	writeFile(t, root, "note.txt", "main dirty\n")
	writeFile(t, featurePath, "note.txt", "feature dirty\n")
	writeFile(t, featurePath, "untracked.txt", "untracked\n")
	ctx := context.Background()

	mainController := app.NewControllerWithStateDir(t.TempDir())
	defer mainController.Close()
	if err := mainController.OpenProject(ctx, root); err != nil {
		t.Fatal(err)
	}
	if _, err := mainController.RequestForceRemoveWorktree(ctx, root); err == nil || !strings.Contains(err.Error(), "current Project") {
		t.Fatalf("force current Project error = %v", err)
	}
	if _, err := mainController.RequestForceRemoveWorktree(ctx, cleanPath); err == nil || !strings.Contains(err.Error(), "no uncommitted changes") {
		t.Fatalf("force clean worktree error = %v", err)
	}

	featureController := app.NewControllerWithStateDir(t.TempDir())
	defer featureController.Close()
	if err := featureController.OpenProject(ctx, featurePath); err != nil {
		t.Fatal(err)
	}
	if _, err := featureController.RequestForceRemoveWorktree(ctx, featurePath); err == nil || !strings.Contains(err.Error(), "current Project") {
		t.Fatalf("force current linked Project error = %v", err)
	}
	if _, err := featureController.RequestForceRemoveWorktree(ctx, root); err == nil || !strings.Contains(err.Error(), "main worktree") {
		t.Fatalf("force main worktree error = %v", err)
	}

	git(t, root, "worktree", "lock", "--reason", "held for review", featurePath)
	if _, err := mainController.RequestForceRemoveWorktree(ctx, featurePath); err == nil || !strings.Contains(err.Error(), "locked") || !strings.Contains(err.Error(), "held for review") {
		t.Fatalf("force locked worktree error = %v", err)
	}
	git(t, root, "worktree", "unlock", featurePath)
	if _, err := mainController.RequestForceRemoveWorktree(ctx, filepath.Join(parent, "never-added")); err == nil || !strings.Contains(err.Error(), "not a worktree") {
		t.Fatalf("force unknown worktree error = %v", err)
	}

	if err := os.RemoveAll(featurePath); err != nil {
		t.Fatal(err)
	}
	if _, err := mainController.RequestForceRemoveWorktree(ctx, featurePath); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("force missing worktree error = %v", err)
	}
}
