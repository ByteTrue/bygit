package desktop

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func TestSourceControlCommitLifecycleAndDiagnosticsUseSharedController(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		desktopGit(t, root, args...)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(),
		WatcherFactory: func(string) (app.ProjectWatcher, error) {
			return nil, fmt.Errorf("watcher unavailable for test")
		},
	})
	if err != nil {
		t.Fatal(err)
	}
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
	tt.Frame()

	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("first\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 1 })
	tt.Frame()
	if err := tt.Click("Commit message"); err != nil {
		t.Fatalf("commit message input is missing: %v; texts=%v", err, tt.Texts())
	}
	tt.Type("first from UI")
	if err := tt.Click("Commit"); err != nil {
		t.Fatalf("Commit button is missing: %v; texts=%v", err, tt.Texts())
	}
	if got := desktopGit(t, root, "log", "-1", "--format=%s"); got != "first from UI\n" {
		t.Fatalf("UI commit subject = %q", got)
	}
	if shell.commitMessage != "" {
		t.Fatalf("successful commit left message %q", shell.commitMessage)
	}

	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("amended\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	shell.commitMessage = "amended from UI"
	tt.Frame()
	if err := tt.Click("Amend"); err != nil {
		t.Fatalf("Amend option is missing: %v", err)
	}
	if err := tt.Click("Commit"); err != nil {
		t.Fatal(err)
	}
	if got := desktopGit(t, root, "log", "-1", "--format=%s"); got != "amended from UI\n" {
		t.Fatalf("UI amend subject = %q", got)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "rev-list", "--count", "HEAD")); got != "2" {
		t.Fatalf("UI amend created another commit; count = %s", got)
	}

	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("no verify\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	hookMarker := filepath.Join(root, ".git", "pre-commit-ran")
	hook := fmt.Sprintf("#!/bin/sh\nprintf ran > %q\nprintf 'hook stdout sentinel\\n'\nprintf 'hook stderr sentinel\\n' >&2\nexit 1\n", hookMarker)
	if err := os.WriteFile(filepath.Join(root, ".git", "hooks", "pre-commit"), []byte(hook), 0o700); err != nil {
		t.Fatal(err)
	}
	shell.commitMessage = "bypass hook"
	tt.Frame()
	if err := tt.Click("Amend"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Commit"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := strings.TrimSpace(desktopGit(t, root, "rev-list", "--count", "HEAD")); got != "2" {
		t.Fatalf("failed hook created a commit; count = %s", got)
	}
	if !tt.HasText("Could not create commit") {
		t.Fatalf("failed hook did not render notification: %v", tt.Texts())
	}
	if !tt.HasText("Automatic External Change refresh is unavailable; use Refresh") {
		t.Fatalf("commit diagnostic hid External Change warning: %v", tt.Texts())
	}
	if strings.Contains(strings.Join(tt.Texts(), "\n"), "hook stdout sentinel") {
		t.Fatal("diagnostics were not initially collapsed")
	}
	if err := tt.Click("Diagnostics"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	texts := strings.Join(tt.Texts(), "\n")
	for _, want := range []string{"hook stdout sentinel", "hook stderr sentinel", "git --no-optional-locks commit"} {
		if !strings.Contains(texts, want) {
			t.Fatalf("expanded diagnostics missing %q: %s", want, texts)
		}
	}
	if err := tt.Click("No Verify"); err != nil {
		t.Fatalf("No Verify option is missing: %v", err)
	}
	if err := tt.Click("Commit"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "rev-list", "--count", "HEAD")); got != "3" {
		t.Fatalf("UI no-verify did not commit; count = %s", got)
	}
	if got := desktopGit(t, root, "log", "-1", "--format=%s"); got != "bypass hook\n" {
		t.Fatalf("UI no-verify subject = %q", got)
	}

	tt.Frame()
	if err := tt.Click("Undo Commit"); err != nil {
		t.Fatalf("Undo Commit button is missing: %v", err)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "rev-list", "--count", "HEAD")); got != "2" {
		t.Fatalf("UI undo count = %s, want 2", got)
	}
	if got := desktopGit(t, root, "show", ":note.txt"); got != "no verify\n" {
		t.Fatalf("UI undo did not restore index: %q", got)
	}
}

func TestSourceControlCommitOptionsAndMergeUndoConfirmationUseSharedController(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		desktopGit(t, root, args...)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(),
		WatcherFactory: func(string) (app.ProjectWatcher, error) {
			return nil, fmt.Errorf("watcher unavailable for test")
		},
	})
	if err != nil {
		t.Fatal(err)
	}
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
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("tracked from UI\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "untracked.txt"), []byte("leave me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 2 })
	tt.Frame()

	shell.commitMessage = "all signed from UI"
	if err := tt.Click("Commit All"); err != nil {
		t.Fatalf("Commit All option is missing: %v; texts=%v", err, tt.Texts())
	}
	if err := tt.Click("Sign-off"); err != nil {
		t.Fatalf("Sign-off option is missing: %v; texts=%v", err, tt.Texts())
	}
	if err := tt.Click("Commit"); err != nil {
		t.Fatal(err)
	}
	if got := desktopGit(t, root, "log", "-1", "--format=%s"); got != "all signed from UI\n" {
		t.Fatalf("UI commit-all subject = %q", got)
	}
	if got := desktopGit(t, root, "show", "HEAD:note.txt"); got != "tracked from UI\n" {
		t.Fatalf("UI commit-all blob = %q", got)
	}
	if got := desktopGit(t, root, "status", "--porcelain=v1", "--untracked-files=all"); got != "?? untracked.txt\n" {
		t.Fatalf("UI commit-all staged untracked work: %q", got)
	}
	body := desktopGit(t, root, "log", "-1", "--format=%B")
	if !strings.Contains(body, "Signed-off-by: bygit tests <tests@example.invalid>") {
		t.Fatalf("UI sign-off body = %q", body)
	}

	if err := tt.Click("Commit All"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Sign-off"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Empty"); err != nil {
		t.Fatalf("Empty option is missing: %v; texts=%v", err, tt.Texts())
	}
	shell.commitMessage = "empty from UI"
	tt.Frame()
	if err := tt.Click("Commit"); err != nil {
		t.Fatal(err)
	}
	if got := desktopGit(t, root, "log", "-1", "--format=%s"); got != "empty from UI\n" {
		t.Fatalf("UI empty subject = %q", got)
	}
	if got := desktopGit(t, root, "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD^", "HEAD"); got != "" {
		t.Fatalf("UI empty commit changed the tree: %q", got)
	}

	baseBranch := strings.TrimSpace(desktopGit(t, root, "symbolic-ref", "--short", "HEAD"))
	desktopGit(t, root, "checkout", "-b", "feature")
	if err := os.WriteFile(filepath.Join(root, "feature.txt"), []byte("merged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "feature.txt")
	desktopGit(t, root, "commit", "-m", "feature")
	desktopGit(t, root, "checkout", baseBranch)
	desktopGit(t, root, "merge", "--no-ff", "feature", "-m", "merge feature")
	mergeHead := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	firstParent := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD^1"))
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading })

	confirmationCalls := 0
	var seen app.UndoCommitConfirmation
	shell.confirmUndoMerge = func(confirmation app.UndoCommitConfirmation) (bool, error) {
		confirmationCalls++
		seen = confirmation
		return false, nil
	}
	tt.Frame()
	if err := tt.Click("Undo Commit"); err != nil {
		t.Fatal(err)
	}
	if confirmationCalls != 1 || !seen.Merge || !strings.Contains(seen.Impact, "merge result") {
		t.Fatalf("merge undo confirmation = calls %d, %+v", confirmationCalls, seen)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD")); got != mergeHead {
		t.Fatalf("cancelled merge undo moved HEAD to %s", got)
	}
	if shell.commitRunning {
		t.Fatal("cancelled merge undo left the commit action running")
	}

	shell.confirmUndoMerge = func(confirmation app.UndoCommitConfirmation) (bool, error) {
		confirmationCalls++
		return true, nil
	}
	tt.Frame()
	if err := tt.Click("Undo Commit"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD")); got != firstParent {
		t.Fatalf("confirmed merge undo HEAD = %s, want first parent %s", got, firstParent)
	}
	if got := desktopGit(t, root, "show", ":feature.txt"); got != "merged\n" {
		t.Fatalf("merge undo did not keep the merged contents staged: %q", got)
	}
	if _, err := os.Stat(filepath.Join(root, "feature.txt")); err != nil {
		t.Fatalf("merge undo did not preserve the working tree: %v", err)
	}
	if confirmationCalls != 2 {
		t.Fatalf("merge undo confirmation calls = %d, want 2", confirmationCalls)
	}

	confirmationCalls = 0
	shell.confirmUndoMerge = func(confirmation app.UndoCommitConfirmation) (bool, error) {
		confirmationCalls++
		return true, nil
	}
	before := strings.TrimSpace(desktopGit(t, root, "rev-list", "--count", "HEAD"))
	tt.Frame()
	if err := tt.Click("Undo Commit"); err != nil {
		t.Fatal(err)
	}
	if confirmationCalls != 0 {
		t.Fatalf("ordinary undo prompted for merge confirmation %d times", confirmationCalls)
	}
	after := strings.TrimSpace(desktopGit(t, root, "rev-list", "--count", "HEAD"))
	if before == after {
		t.Fatalf("ordinary undo did not move HEAD; count stayed %s", after)
	}
}
