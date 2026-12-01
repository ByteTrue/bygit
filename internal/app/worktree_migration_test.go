package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
)

func initMigrationRepo(t *testing.T) (parent, root, target string) {
	t.Helper()
	parent, root = initWorktreeRepo(t)
	git(t, root, "branch", "feature")
	target = filepath.Join(parent, "feature-wt")
	git(t, root, "worktree", "add", target, "feature")
	return parent, root, target
}

func TestMigrateWorktreeChangesMovesStagedWorkingAndUntracked(t *testing.T) {
	_, root, target := initMigrationRepo(t)
	sourceHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	targetHead := strings.TrimSpace(git(t, target, "rev-parse", "HEAD"))
	writeFile(t, root, "note.txt", "source note\n")
	writeFile(t, root, "staged.txt", "staged source\n")
	git(t, root, "add", "staged.txt")
	writeFile(t, root, "untracked.txt", "untracked source\n")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	ctx := context.Background()
	if err := controller.OpenProject(ctx, root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(ctx, "note.txt"); err != nil {
		t.Fatal(err)
	}
	if text := controller.Snapshot().Document.Text; text != "source note\n" {
		t.Fatalf("open document text = %q, want source note", text)
	}

	confirmation, err := controller.RequestMigrateWorktreeChanges(ctx, target)
	if err != nil {
		t.Fatalf("RequestMigrateWorktreeChanges: %v", err)
	}
	if !samePath(confirmation.Source, root) || !samePath(confirmation.Target, target) {
		t.Fatalf("migration endpoints = %+v", confirmation)
	}
	if confirmation.SourceBranch != strings.TrimSpace(git(t, root, "branch", "--show-current")) || confirmation.TargetBranch != "feature" {
		t.Fatalf("migration branches = %+v", confirmation)
	}
	for _, path := range []string{"note.txt", "staged.txt", "untracked.txt"} {
		if !containsString(confirmation.Paths, path) {
			t.Fatalf("migration paths %v missing %q", confirmation.Paths, path)
		}
	}
	for _, want := range []string{"source worktree becomes clean", "staged changes stay staged", "Commits, branches, ignored files", "Existing target changes are preserved", "both worktrees are restored", "Cancel is the safe default"} {
		if !strings.Contains(confirmation.Impact, want) {
			t.Fatalf("migration impact %q missing %q", confirmation.Impact, want)
		}
	}
	if status := strings.TrimSpace(git(t, root, "status", "--porcelain")); status == "" {
		t.Fatal("request migrated before confirmation")
	}

	if err := controller.ConfirmMigrateWorktreeChanges(ctx, confirmation); err != nil {
		t.Fatalf("ConfirmMigrateWorktreeChanges: %v", err)
	}
	if status := strings.TrimSpace(git(t, root, "status", "--porcelain")); status != "" {
		t.Fatalf("source status after migration = %q, want clean", status)
	}
	assertFileContents(t, filepath.Join(root, "note.txt"), "base\n")
	if _, err := os.Stat(filepath.Join(root, "staged.txt")); !os.IsNotExist(err) {
		t.Fatalf("source staged file still exists: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "untracked.txt")); !os.IsNotExist(err) {
		t.Fatalf("source untracked file still exists: %v", err)
	}
	assertFileContents(t, filepath.Join(target, "note.txt"), "source note\n")
	assertFileContents(t, filepath.Join(target, "staged.txt"), "staged source\n")
	assertFileContents(t, filepath.Join(target, "untracked.txt"), "untracked source\n")
	targetStatus := git(t, target, "status", "--porcelain")
	for _, want := range []string{" M note.txt", "A  staged.txt", "?? untracked.txt"} {
		if !strings.Contains(targetStatus, want) {
			t.Fatalf("target status %q missing %q", targetStatus, want)
		}
	}
	if staged := strings.TrimSpace(git(t, target, "diff", "--cached", "--name-only")); staged != "staged.txt" {
		t.Fatalf("target staged paths = %q, want staged.txt", staged)
	}
	if head := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); head != sourceHead {
		t.Fatalf("source HEAD = %q, want %q", head, sourceHead)
	}
	if head := strings.TrimSpace(git(t, target, "rev-parse", "HEAD")); head != targetHead {
		t.Fatalf("target HEAD = %q, want %q", head, targetHead)
	}
	if stashes := strings.TrimSpace(git(t, root, "stash", "list")); stashes != "" {
		t.Fatalf("stash entries after migration = %q, want none", stashes)
	}

	state := controller.SourceControlState()
	if len(state.Changes) != 0 {
		t.Fatalf("source Source Control changes after migration = %+v", state.Changes)
	}
	if text := controller.Snapshot().Document.Text; text != "base\n" {
		t.Fatalf("document after migration = %q, want restored base text", text)
	}
	if state.Notification == nil || state.Notification.Summary != "Worktree changes migrated" {
		t.Fatalf("migration notification = %+v", state.Notification)
	}
	if err := controller.ConfirmMigrateWorktreeChanges(ctx, confirmation); err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("reused migration confirmation = %v", err)
	}
}

func TestMigrateWorktreeChangesPreservesNonOverlappingTargetChanges(t *testing.T) {
	parent, root := initWorktreeRepo(t)
	writeFile(t, root, "target.txt", "base target\n")
	git(t, root, "add", "target.txt")
	git(t, root, "commit", "-m", "target base")
	git(t, root, "branch", "feature")
	target := filepath.Join(parent, "feature-wt")
	git(t, root, "worktree", "add", target, "feature")

	writeFile(t, root, "note.txt", "source note\n")
	writeFile(t, root, "source-only.txt", "source only\n")
	writeFile(t, target, "target.txt", "target work in progress\n")
	writeFile(t, target, "target-only.txt", "target only\n")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	ctx := context.Background()
	if err := controller.OpenProject(ctx, root); err != nil {
		t.Fatal(err)
	}
	confirmation, err := controller.RequestMigrateWorktreeChanges(ctx, target)
	if err != nil {
		t.Fatalf("RequestMigrateWorktreeChanges: %v", err)
	}
	if err := controller.ConfirmMigrateWorktreeChanges(ctx, confirmation); err != nil {
		t.Fatalf("ConfirmMigrateWorktreeChanges: %v", err)
	}

	assertFileContents(t, filepath.Join(target, "target.txt"), "target work in progress\n")
	assertFileContents(t, filepath.Join(target, "target-only.txt"), "target only\n")
	assertFileContents(t, filepath.Join(target, "note.txt"), "source note\n")
	assertFileContents(t, filepath.Join(target, "source-only.txt"), "source only\n")
	if status := strings.TrimSpace(git(t, root, "status", "--porcelain")); status != "" {
		t.Fatalf("source status = %q, want clean", status)
	}
	targetStatus := git(t, target, "status", "--porcelain")
	for _, want := range []string{" M note.txt", "?? source-only.txt", " M target.txt", "?? target-only.txt"} {
		if !strings.Contains(targetStatus, want) {
			t.Fatalf("target status %q missing %q", targetStatus, want)
		}
	}
	if stashes := strings.TrimSpace(git(t, root, "stash", "list")); stashes != "" {
		t.Fatalf("stash entries after migration = %q, want none", stashes)
	}
}

func TestMigrateWorktreeChangesRefusesTargetOverlapWithoutChangingEitherWorktree(t *testing.T) {
	_, root, target := initMigrationRepo(t)
	writeFile(t, root, "note.txt", "source note\n")
	writeFile(t, root, "source-only.txt", "source only\n")
	writeFile(t, target, "note.txt", "target note\n")
	writeFile(t, target, "target-only.txt", "target only\n")
	sourceStatus := git(t, root, "status", "--porcelain")
	targetStatus := git(t, target, "status", "--porcelain")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	ctx := context.Background()
	if err := controller.OpenProject(ctx, root); err != nil {
		t.Fatal(err)
	}
	_, err := controller.RequestMigrateWorktreeChanges(ctx, target)
	if err == nil || !strings.Contains(err.Error(), "target worktree already has uncommitted changes") || !strings.Contains(err.Error(), "note.txt") {
		t.Fatalf("overlap error = %v", err)
	}
	if got := git(t, root, "status", "--porcelain"); got != sourceStatus {
		t.Fatalf("source status changed by refused migration:\n%s\nwant:\n%s", got, sourceStatus)
	}
	if got := git(t, target, "status", "--porcelain"); got != targetStatus {
		t.Fatalf("target status changed by refused migration:\n%s\nwant:\n%s", got, targetStatus)
	}
	assertFileContents(t, filepath.Join(root, "note.txt"), "source note\n")
	assertFileContents(t, filepath.Join(target, "note.txt"), "target note\n")
	if stashes := strings.TrimSpace(git(t, root, "stash", "list")); stashes != "" {
		t.Fatalf("refused migration created stashes: %q", stashes)
	}
}

func TestMigrateWorktreeChangesRefusesTargetStagedChanges(t *testing.T) {
	_, root, target := initMigrationRepo(t)
	writeFile(t, root, "note.txt", "source note\n")
	writeFile(t, target, "staged-target.txt", "staged target\n")
	git(t, target, "add", "staged-target.txt")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	ctx := context.Background()
	if err := controller.OpenProject(ctx, root); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.RequestMigrateWorktreeChanges(ctx, target); err == nil || !strings.Contains(err.Error(), "target worktree has staged changes") || !strings.Contains(err.Error(), "staged-target.txt") {
		t.Fatalf("target staged error = %v", err)
	}
	assertFileContents(t, filepath.Join(root, "note.txt"), "source note\n")
	assertFileContents(t, filepath.Join(target, "staged-target.txt"), "staged target\n")
	if status := strings.TrimSpace(git(t, root, "stash", "list")); status != "" {
		t.Fatalf("refused migration created stashes: %q", status)
	}
}

func TestMigrateWorktreeChangesRefusesUnsavedDocumentsAndCleanSource(t *testing.T) {
	_, root, target := initMigrationRepo(t)
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	ctx := context.Background()
	if err := controller.OpenProject(ctx, root); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.RequestMigrateWorktreeChanges(ctx, target); err == nil || !strings.Contains(err.Error(), "no uncommitted changes") {
		t.Fatalf("clean source error = %v", err)
	}

	writeFile(t, root, "note.txt", "source note\n")
	if err := controller.OpenDocument(ctx, "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("precious unsaved draft\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.RequestMigrateWorktreeChanges(ctx, target); err == nil || !strings.Contains(err.Error(), "unsaved documents") || !strings.Contains(err.Error(), "note.txt") {
		t.Fatalf("unsaved document error = %v", err)
	}
	assertFileContents(t, filepath.Join(root, "note.txt"), "source note\n")
	if text := controller.Snapshot().Document.Text; text != "precious unsaved draft\n" {
		t.Fatalf("unsaved draft was changed: %q", text)
	}
	if status := strings.TrimSpace(git(t, root, "stash", "list")); status != "" {
		t.Fatalf("refused migration created stashes: %q", status)
	}
}

func TestMigrateWorktreeChangesRestoresBothWorktreesOnRealGitConflict(t *testing.T) {
	_, root, target := initMigrationRepo(t)
	writeFile(t, target, "note.txt", "target branch note\n")
	git(t, target, "add", "note.txt")
	git(t, target, "commit", "-m", "target changes note")
	targetHead := strings.TrimSpace(git(t, target, "rev-parse", "HEAD"))
	writeFile(t, target, "target-only.txt", "target only\n")
	writeFile(t, root, "note.txt", "source change\n")
	sourceStatus := git(t, root, "status", "--porcelain")
	targetStatus := git(t, target, "status", "--porcelain")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	ctx := context.Background()
	if err := controller.OpenProject(ctx, root); err != nil {
		t.Fatal(err)
	}
	confirmation, err := controller.RequestMigrateWorktreeChanges(ctx, target)
	if err != nil {
		t.Fatalf("RequestMigrateWorktreeChanges: %v", err)
	}
	err = controller.ConfirmMigrateWorktreeChanges(ctx, confirmation)
	if err == nil {
		t.Fatal("migration onto a conflicting target commit succeeded")
	}
	if !strings.Contains(err.Error(), "CONFLICT") || !strings.Contains(err.Error(), "both worktrees were restored") {
		t.Fatalf("conflict error = %v", err)
	}
	assertFileContents(t, filepath.Join(root, "note.txt"), "source change\n")
	assertFileContents(t, filepath.Join(target, "note.txt"), "target branch note\n")
	assertFileContents(t, filepath.Join(target, "target-only.txt"), "target only\n")
	if got := git(t, root, "status", "--porcelain"); got != sourceStatus {
		t.Fatalf("source status after rollback:\n%s\nwant:\n%s", got, sourceStatus)
	}
	if got := git(t, target, "status", "--porcelain"); got != targetStatus {
		t.Fatalf("target status after rollback:\n%s\nwant:\n%s", got, targetStatus)
	}
	if head := strings.TrimSpace(git(t, target, "rev-parse", "HEAD")); head != targetHead {
		t.Fatalf("target HEAD after rollback = %q, want %q", head, targetHead)
	}
	if stashes := strings.TrimSpace(git(t, root, "stash", "list")); stashes != "" {
		t.Fatalf("stash entries after rollback = %q, want none", stashes)
	}
}

func TestMigrateWorktreeChangesRejectsStaleConfirmationAndCancel(t *testing.T) {
	_, root, target := initMigrationRepo(t)
	writeFile(t, root, "note.txt", "source note\n")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	ctx := context.Background()
	if err := controller.OpenProject(ctx, root); err != nil {
		t.Fatal(err)
	}

	confirmation, err := controller.RequestMigrateWorktreeChanges(ctx, target)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "extra.txt", "source changed after request\n")
	if err := controller.ConfirmMigrateWorktreeChanges(ctx, confirmation); err == nil || !strings.Contains(err.Error(), "source worktree changed since the migration request") {
		t.Fatalf("stale source confirmation = %v", err)
	}
	assertFileContents(t, filepath.Join(root, "note.txt"), "source note\n")
	assertFileContents(t, filepath.Join(root, "extra.txt"), "source changed after request\n")
	if status := strings.TrimSpace(git(t, target, "status", "--porcelain")); status != "" {
		t.Fatalf("stale source confirmation changed target status = %q", status)
	}

	confirmation, err = controller.RequestMigrateWorktreeChanges(ctx, target)
	if err != nil {
		t.Fatal(err)
	}
	controller.CancelMigrateWorktreeChanges()
	if err := controller.ConfirmMigrateWorktreeChanges(ctx, confirmation); err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("confirm after cancel = %v", err)
	}

	confirmation, err = controller.RequestMigrateWorktreeChanges(ctx, target)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, target, "target-extra.txt", "target changed after request\n")
	if err := controller.ConfirmMigrateWorktreeChanges(ctx, confirmation); err == nil || !strings.Contains(err.Error(), "target worktree changed since the migration request") {
		t.Fatalf("stale target confirmation = %v", err)
	}
	assertFileContents(t, filepath.Join(target, "target-extra.txt"), "target changed after request\n")
	if status := strings.TrimSpace(git(t, root, "stash", "list")); status != "" {
		t.Fatalf("stale confirmations created stashes: %q", status)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func assertFileContents(t *testing.T, path, want string) {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if string(contents) != want {
		t.Fatalf("%s contents = %q, want %q", path, contents, want)
	}
}
