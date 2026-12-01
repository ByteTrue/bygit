package app_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
)

func TestCommitCreatesCommitFromStagedChangesAndRefreshesSourceControl(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "committed text\n")
	git(t, root, "add", "note.txt")

	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1
	})
	controller.SelectChange(state.Changes[0])
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && s.Diff.Area == app.Staged && !s.DiffLoading
	})

	if err := controller.Commit(context.Background(), app.CommitOptions{Message: "save staged note"}); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	if got := git(t, root, "log", "-1", "--format=%s"); got != "save staged note\n" {
		t.Fatalf("commit subject = %q", got)
	}
	if got := git(t, root, "show", "HEAD:note.txt"); got != "committed text\n" {
		t.Fatalf("committed blob = %q", got)
	}
	git(t, root, "diff", "--cached", "--quiet")
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 0 && s.Diff == nil
	})
	if state.Selected != nil {
		t.Fatalf("committed selection remains: %+v", state.Selected)
	}
}

func TestCommitHookFailureKeepsIndexAndPublishesCompleteDiagnostics(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "staged but rejected\n")
	git(t, root, "add", "note.txt")
	hook := "#!/bin/sh\nprintf 'hook stdout sentinel\\n'\nprintf 'hook stderr sentinel\\n' >&2\nexit 23\n"
	if err := os.WriteFile(filepath.Join(root, ".git", "hooks", "pre-commit"), []byte(hook), 0o700); err != nil {
		t.Fatal(err)
	}
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1
	})

	err = controller.Commit(context.Background(), app.CommitOptions{Message: "must not exist"})
	if err == nil {
		t.Fatal("Commit succeeded despite a failing pre-commit hook")
	}
	if _, headErr := runGit(root, "rev-parse", "--verify", "HEAD"); headErr == nil {
		t.Fatal("failed hook still created HEAD")
	}
	if got := git(t, root, "show", ":note.txt"); got != "staged but rejected\n" {
		t.Fatalf("failed hook changed index blob = %q", got)
	}
	state := controller.SourceControlState()
	if state.Notification == nil {
		t.Fatal("failed hook produced no notification")
	}
	for _, want := range []string{"hook stdout sentinel", "hook stderr sentinel", "git --no-optional-locks commit"} {
		if !strings.Contains(state.Notification.Detail, want) {
			t.Fatalf("diagnostic %q does not contain %q", state.Notification.Detail, want)
		}
	}
	if len(state.Changes) != 1 || state.Changes[0].Area != app.Staged {
		t.Fatalf("failed commit changed Source Control state: %+v", state.Changes)
	}
}

func TestCommitRunsHooksAndPublishesSuccessOutput(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "hooked commit\n")
	git(t, root, "add", "note.txt")
	hookOrder := filepath.Join(root, ".git", "hook-order")
	hooks := map[string]string{
		"pre-commit":  fmt.Sprintf("#!/bin/sh\nprintf 'pre-commit ran\\n' >> %q\nprintf 'pre-commit output\\n'\n", hookOrder),
		"commit-msg":  fmt.Sprintf("#!/bin/sh\nprintf 'commit-msg ran\\n' >> %q\nprintf 'commit-msg output\\n'\n", hookOrder),
		"post-commit": fmt.Sprintf("#!/bin/sh\nprintf 'post-commit ran\\n' >> %q\nprintf 'post-commit output\\n'\n", hookOrder),
	}
	for name, body := range hooks {
		if err := os.WriteFile(filepath.Join(root, ".git", "hooks", name), []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.Commit(context.Background(), app.CommitOptions{Message: "hooks visible"}); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	order, err := os.ReadFile(filepath.Join(root, ".git", "hook-order"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(order), "pre-commit ran\ncommit-msg ran\npost-commit ran\n"; got != want {
		t.Fatalf("hook order = %q, want %q", got, want)
	}
	notification := controller.SourceControlState().Notification
	if notification == nil || !notification.Success {
		t.Fatalf("successful commit notification = %+v", notification)
	}
	for _, want := range []string{"pre-commit output", "commit-msg output", "post-commit output"} {
		if !strings.Contains(notification.Detail, want) {
			t.Fatalf("success diagnostic %q does not contain %q", notification.Detail, want)
		}
	}
}

func TestCommitRefreshesOpenDiffToRemainingWorkingTreeChanges(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "staged\n")
	git(t, root, "add", "note.txt")
	writeFile(t, root, "note.txt", "working\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 2
	})
	controller.SelectChange(state.Changes[1])
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && s.Diff.Area == app.Staged && !s.DiffLoading
	})

	if err := controller.Commit(context.Background(), app.CommitOptions{Message: "only staged"}); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if got := git(t, root, "show", "HEAD:note.txt"); got != "staged\n" {
		t.Fatalf("HEAD blob = %q, want staged version", got)
	}
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && s.Diff != nil && !s.DiffLoading
	})
	if len(state.Changes) != 1 || state.Changes[0].Area != app.WorkingTree {
		t.Fatalf("remaining changes = %+v", state.Changes)
	}
	if state.Selected == nil || state.Selected.Area != app.WorkingTree || state.Diff.Area != app.WorkingTree {
		t.Fatalf("selection/diff did not move to working tree: selected=%+v diff=%+v", state.Selected, state.Diff)
	}
	if state.Diff.OldText != "staged\n" || state.Diff.CurrentText != "working\n" {
		t.Fatalf("remaining diff is stale: %+v", state.Diff)
	}
	if state.Document.Area != app.WorkingTree || state.Document.Text != "working\n" || state.Document.Dirty {
		t.Fatalf("shared Document is stale after commit: %+v", state.Document)
	}
}

func TestUndoCommitSoftResetsHeadAndRestoresCommittedChangesToIndex(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	base := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	writeFile(t, root, "note.txt", "committed\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "to undo")
	writeFile(t, root, "note.txt", "still in working tree\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1
	})
	controller.SelectChange(state.Changes[0])
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && s.Diff.Area == app.WorkingTree && !s.DiffLoading
	})

	if err := controller.UndoCommit(context.Background()); err != nil {
		t.Fatalf("UndoCommit: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != base {
		t.Fatalf("HEAD = %s, want base %s", got, base)
	}
	if got := git(t, root, "show", ":note.txt"); got != "committed\n" {
		t.Fatalf("index after undo = %q, want committed version", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "still in working tree\n" {
		t.Fatalf("undo changed working tree = %q", got)
	}
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 2 && s.Diff != nil && !s.DiffLoading
	})
	if state.Selected == nil || state.Selected.Area != app.Staged || state.Diff.Area != app.Staged {
		t.Fatalf("undo did not select restored staged diff: %+v", state)
	}
	if state.Diff.CurrentText != "committed\n" {
		t.Fatalf("restored staged diff = %+v", state.Diff)
	}
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Commit undone" {
		t.Fatalf("undo notification = %+v", state.Notification)
	}
}

func TestCommitNoVerifySkipsPreCommitAndCommitMsgButRunsPostCommit(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "committed without verification\n")
	git(t, root, "add", "note.txt")
	blocked := filepath.Join(root, ".git", "blocked-hooks")
	postCommit := filepath.Join(root, ".git", "post-commit-ran")
	hooks := map[string]string{
		"pre-commit":  fmt.Sprintf("#!/bin/sh\nprintf blocked >> %q\nexit 1\n", blocked),
		"commit-msg":  fmt.Sprintf("#!/bin/sh\nprintf blocked >> %q\nexit 1\n", blocked),
		"post-commit": fmt.Sprintf("#!/bin/sh\nprintf 'post-commit output\\n'\nprintf ran > %q\n", postCommit),
	}
	for name, body := range hooks {
		if err := os.WriteFile(filepath.Join(root, ".git", "hooks", name), []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.Commit(context.Background(), app.CommitOptions{Message: "skip verification", NoVerify: true}); err != nil {
		t.Fatalf("Commit --no-verify: %v", err)
	}
	if _, err := os.Stat(blocked); !os.IsNotExist(err) {
		t.Fatalf("pre-commit or commit-msg ran despite --no-verify: %v", err)
	}
	if got := string(mustReadFile(t, postCommit)); got != "ran" {
		t.Fatalf("post-commit marker = %q", got)
	}
	notification := controller.SourceControlState().Notification
	if notification == nil || !notification.Success || !strings.Contains(notification.Detail, "post-commit output") || !strings.Contains(notification.Detail, "--no-verify") {
		t.Fatalf("no-verify notification = %+v", notification)
	}
}

func TestCommitAmendReplacesHeadWithoutAddingAParent(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "original\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "original subject")
	original := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	writeFile(t, root, "note.txt", "amended\n")
	git(t, root, "add", "note.txt")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.Commit(context.Background(), app.CommitOptions{Message: "amended subject", Amend: true}); err != nil {
		t.Fatalf("Commit --amend: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-list", "--count", "HEAD")); got != "1" {
		t.Fatalf("commit count after amend = %s, want 1", got)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got == original {
		t.Fatal("amend did not replace HEAD")
	}
	if got := git(t, root, "log", "-1", "--format=%s"); got != "amended subject\n" {
		t.Fatalf("amended subject = %q", got)
	}
	if got := git(t, root, "show", "HEAD:note.txt"); got != "amended\n" {
		t.Fatalf("amended blob = %q", got)
	}
	if notification := controller.SourceControlState().Notification; notification == nil || notification.Summary != "Commit amended" || !notification.Success {
		t.Fatalf("amend notification = %+v", notification)
	}
}

func TestCommitWithoutStagedChangesFailsLikeSystemGit(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	head := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	err = controller.Commit(context.Background(), app.CommitOptions{Message: "empty"})
	if err == nil {
		t.Fatal("Commit without staged changes succeeded")
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != head {
		t.Fatalf("empty commit moved HEAD to %s", got)
	}
	notification := controller.SourceControlState().Notification
	if notification == nil || notification.Success || !strings.Contains(notification.Detail, "nothing to commit") {
		t.Fatalf("empty commit diagnostic = %+v", notification)
	}
}

func TestUndoCommitRemovesRootCommitAndLeavesFilesUntracked(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "root\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "root")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.UndoCommit(context.Background()); err != nil {
		t.Fatalf("UndoCommit on root commit: %v", err)
	}
	if _, err := runGit(root, "rev-parse", "--verify", "HEAD"); err == nil {
		t.Fatal("undo of root commit left HEAD pointing at a commit")
	}
	if got := git(t, root, "status", "--porcelain=v1", "--untracked-files=all"); got != "?? note.txt\n" {
		t.Fatalf("status after root undo = %q, want untracked note.txt", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "root\n" {
		t.Fatalf("root undo changed working tree = %q", got)
	}
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.Untracked
	})
	if state.Changes[0].Path != "note.txt" || state.Changes[0].Status != app.Added {
		t.Fatalf("root undo changes = %+v", state.Changes)
	}
	notification := state.Notification
	if notification == nil || !notification.Success || notification.Summary != "Commit undone" {
		t.Fatalf("root undo notification = %+v", notification)
	}
}

func TestCommitAllIncludesTrackedChangesAndLeavesUntrackedFiles(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "staged.txt", "staged base\n")
	writeFile(t, root, "working.txt", "working base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "staged.txt", "staged change\n")
	git(t, root, "add", "staged.txt")
	writeFile(t, root, "working.txt", "working change\n")
	writeFile(t, root, "untracked.txt", "untracked\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.Commit(context.Background(), app.CommitOptions{Message: "commit all tracked", All: true}); err != nil {
		t.Fatalf("Commit --all: %v", err)
	}
	for name, want := range map[string]string{"staged.txt": "staged change\n", "working.txt": "working change\n"} {
		if got := git(t, root, "show", "HEAD:"+name); got != want {
			t.Fatalf("HEAD:%s = %q, want %q", name, got, want)
		}
	}
	if got := git(t, root, "status", "--porcelain=v1", "--untracked-files=all"); got != "?? untracked.txt\n" {
		t.Fatalf("status after commit-all = %q, want only the untracked file", got)
	}
	if got := strings.TrimSpace(git(t, root, "rev-list", "--count", "HEAD")); got != "2" {
		t.Fatalf("commit-all count = %s, want 2", got)
	}
}

func TestCommitEmptyCreatesCommitWithUnchangedTreeAndRefusesWithoutOption(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	err = controller.Commit(context.Background(), app.CommitOptions{Message: "not empty"})
	if err == nil {
		t.Fatal("Commit without --allow-empty succeeded with no changes")
	}
	state := controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || !strings.Contains(state.Notification.Detail, "nothing to commit") {
		t.Fatalf("no-change diagnostic = %+v", state.Notification)
	}
	if got := strings.TrimSpace(git(t, root, "rev-list", "--count", "HEAD")); got != "1" {
		t.Fatalf("refused empty commit changed history; count = %s", got)
	}

	if err := controller.Commit(context.Background(), app.CommitOptions{Message: "empty commit", Empty: true}); err != nil {
		t.Fatalf("Commit --allow-empty: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-list", "--count", "HEAD")); got != "2" {
		t.Fatalf("empty commit count = %s, want 2", got)
	}
	if got := strings.TrimSpace(git(t, root, "rev-list", "--parents", "-n", "1", "HEAD")); len(strings.Fields(got)) != 2 {
		t.Fatalf("empty commit parents = %q, want one parent", got)
	}
	if got := git(t, root, "diff", "--stat", "HEAD^", "HEAD"); got != "" {
		t.Fatalf("empty commit changed the tree: %q", got)
	}
	if got := git(t, root, "log", "-1", "--format=%s"); got != "empty commit\n" {
		t.Fatalf("empty commit subject = %q", got)
	}
}

func TestCommitSignOffAppendsGitTrailer(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "signed\n")
	git(t, root, "add", "note.txt")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.Commit(context.Background(), app.CommitOptions{Message: "signed commit", SignOff: true}); err != nil {
		t.Fatalf("Commit --signoff: %v", err)
	}
	body := git(t, root, "log", "-1", "--format=%B")
	trailer := "Signed-off-by: bygit tests <tests@example.invalid>"
	if !strings.Contains(body, trailer) {
		t.Fatalf("commit body = %q, want trailer %q", body, trailer)
	}
	if !strings.HasSuffix(strings.TrimRight(body, "\n"), trailer) {
		t.Fatalf("trailer is not the final body line: %q", body)
	}
}

func TestUndoMergeCommitRequiresSeparateConfirmation(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "base.txt", "base\n")
	git(t, root, "add", "base.txt")
	git(t, root, "commit", "-m", "base")
	mainBranch := strings.TrimSpace(git(t, root, "symbolic-ref", "--short", "HEAD"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "feature.txt", "feature\n")
	git(t, root, "add", "feature.txt")
	git(t, root, "commit", "-m", "feature")
	git(t, root, "checkout", mainBranch)
	git(t, root, "merge", "--no-ff", "feature", "-m", "merge feature")
	mergeHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	firstParent := strings.TrimSpace(git(t, root, "rev-parse", "HEAD^"))

	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	err = controller.UndoCommit(context.Background())
	if err == nil {
		t.Fatal("UndoCommit undid a merge commit without a separate confirmation")
	}
	if !strings.Contains(err.Error(), "merge commit") || !strings.Contains(err.Error(), "confirmation") {
		t.Fatalf("merge undo refusal = %v, want an actionable confirmation message", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != mergeHead {
		t.Fatalf("refused merge undo moved HEAD to %s", got)
	}

	confirmation, err := controller.RequestUndoCommit(context.Background())
	if err != nil {
		t.Fatalf("RequestUndoCommit: %v", err)
	}
	if !confirmation.Merge || confirmation.Head != mergeHead {
		t.Fatalf("merge confirmation = %+v", confirmation)
	}
	if !strings.Contains(confirmation.Impact, "merge result") {
		t.Fatalf("merge impact %q does not explain the removed merge result", confirmation.Impact)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != mergeHead {
		t.Fatalf("RequestUndoCommit changed HEAD to %s", got)
	}

	controller.CancelUndoCommit()
	if err := controller.ConfirmUndoCommit(context.Background(), confirmation); err == nil {
		t.Fatal("cancelled merge undo confirmation still executed")
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != mergeHead {
		t.Fatalf("cancelled confirmation moved HEAD to %s", got)
	}

	confirmation, err = controller.RequestUndoCommit(context.Background())
	if err != nil {
		t.Fatalf("RequestUndoCommit after cancel: %v", err)
	}
	if err := controller.ConfirmUndoCommit(context.Background(), confirmation); err != nil {
		t.Fatalf("ConfirmUndoCommit: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != firstParent {
		t.Fatalf("HEAD after merge undo = %s, want first parent %s", got, firstParent)
	}
	if got := git(t, root, "show", ":feature.txt"); got != "feature\n" {
		t.Fatalf("merged change after undo = %q, want staged merge result", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "feature.txt"))); got != "feature\n" {
		t.Fatalf("merge undo changed the working tree = %q", got)
	}
	if got := git(t, root, "status", "--porcelain=v1"); got != "A  feature.txt\n" {
		t.Fatalf("status after merge undo = %q, want the merge result staged", got)
	}
	state := controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Commit undone" {
		t.Fatalf("merge undo notification = %+v", state.Notification)
	}
}

func TestCommitOptionsComposeWithHooksAmendAndNoVerify(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "tracked.txt", "base\n")
	git(t, root, "add", "tracked.txt")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "tracked.txt", "working change\n")
	writeFile(t, root, "untracked.txt", "untracked\n")

	marker := filepath.Join(root, ".git", "hook-order")
	hooks := map[string]string{
		"pre-commit":  fmt.Sprintf("#!/bin/sh\nprintf 'pre-commit\\n' >> %q\nprintf 'pre-commit sentinel\\n' >&2\nexit 1\n", marker),
		"commit-msg":  fmt.Sprintf("#!/bin/sh\nprintf 'commit-msg\\n' >> %q\nexit 1\n", marker),
		"post-commit": fmt.Sprintf("#!/bin/sh\nprintf 'post-commit\\n' >> %q\nprintf 'post-commit output\\n'\n", marker),
	}
	for name, body := range hooks {
		if err := os.WriteFile(filepath.Join(root, ".git", "hooks", name), []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	options := app.CommitOptions{Message: "all signed", All: true, SignOff: true, NoVerify: true}
	if err := controller.Commit(context.Background(), options); err != nil {
		t.Fatalf("Commit with all, signoff, and no-verify: %v", err)
	}
	if got := git(t, root, "show", "HEAD:tracked.txt"); got != "working change\n" {
		t.Fatalf("commit-all blob = %q", got)
	}
	if got := git(t, root, "status", "--porcelain=v1", "--untracked-files=all"); got != "?? untracked.txt\n" {
		t.Fatalf("commit-all status = %q", got)
	}
	if got := string(mustReadFile(t, marker)); got != "post-commit\n" {
		t.Fatalf("hook order with no-verify = %q, want only post-commit", got)
	}
	body := git(t, root, "log", "-1", "--format=%B")
	if !strings.Contains(body, "Signed-off-by: bygit tests <tests@example.invalid>") {
		t.Fatalf("signed commit body = %q", body)
	}

	if err := os.WriteFile(marker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	amend := app.CommitOptions{Message: "amended all signed", Amend: true, All: true, Empty: true, SignOff: true, NoVerify: true}
	if err := controller.Commit(context.Background(), amend); err != nil {
		t.Fatalf("Commit amend with empty, signoff, and no-verify: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-list", "--count", "HEAD")); got != "2" {
		t.Fatalf("amend composition count = %s, want 2", got)
	}
	if got := git(t, root, "log", "-1", "--format=%s"); got != "amended all signed\n" {
		t.Fatalf("amend composition subject = %q", got)
	}
	if got := string(mustReadFile(t, marker)); got != "post-commit\n" {
		t.Fatalf("amend hook order = %q, want only post-commit", got)
	}
	body = git(t, root, "log", "-1", "--format=%B")
	if !strings.HasSuffix(strings.TrimRight(body, "\n"), "Signed-off-by: bygit tests <tests@example.invalid>") {
		t.Fatalf("amended trailer is not the final body line: %q", body)
	}

	if err := os.WriteFile(marker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "tracked.txt", "hook must reject\n")
	head := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	err = controller.Commit(context.Background(), app.CommitOptions{Message: "must fail", All: true})
	if err == nil {
		t.Fatal("commit-all succeeded despite a failing pre-commit hook")
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != head {
		t.Fatalf("failed commit-all moved HEAD to %s", got)
	}
	if got := string(mustReadFile(t, marker)); got != "pre-commit\n" {
		t.Fatalf("failed commit-all hook order = %q, want pre-commit only", got)
	}
	notification := controller.SourceControlState().Notification
	if notification == nil || notification.Success || !strings.Contains(notification.Detail, "pre-commit sentinel") {
		t.Fatalf("failed commit-all diagnostic = %+v", notification)
	}

	if err := os.WriteFile(marker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := controller.Commit(context.Background(), app.CommitOptions{Message: "saved after failure", All: true, NoVerify: true}); err != nil {
		t.Fatalf("commit-all after failed hook: %v", err)
	}
	if got := git(t, root, "show", "HEAD:tracked.txt"); got != "hook must reject\n" {
		t.Fatalf("recovered commit-all blob = %q", got)
	}
	if got := string(mustReadFile(t, marker)); got != "post-commit\n" {
		t.Fatalf("recovered hook order = %q, want only post-commit", got)
	}
}

func TestUndoMergeCommitRejectsStaleAndTamperedConfirmations(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "base.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	mainBranch := strings.TrimSpace(git(t, root, "symbolic-ref", "--short", "HEAD"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "feature.txt", "feature\n")
	git(t, root, "add", "feature.txt")
	git(t, root, "commit", "-m", "feature")
	git(t, root, "checkout", mainBranch)
	git(t, root, "merge", "--no-ff", "feature", "-m", "merge feature")
	mergeHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	firstParent := strings.TrimSpace(git(t, root, "rev-parse", "HEAD^1"))

	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	first, err := controller.RequestUndoCommit(context.Background())
	if err != nil || !first.Merge {
		t.Fatalf("first request = %+v, %v", first, err)
	}

	tampered := first
	tampered.Head = firstParent
	if err := controller.ConfirmUndoCommit(context.Background(), tampered); err == nil {
		t.Fatal("confirmation with a tampered HEAD was accepted")
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != mergeHead {
		t.Fatalf("tampered confirmation moved HEAD to %s", got)
	}

	second, err := controller.RequestUndoCommit(context.Background())
	if err != nil {
		t.Fatalf("second request: %v", err)
	}
	if first == second {
		t.Fatal("second request reused the previous confirmation nonce")
	}
	if err := controller.ConfirmUndoCommit(context.Background(), first); err == nil {
		t.Fatal("stale confirmation was accepted after a new request")
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != mergeHead {
		t.Fatalf("stale confirmation moved HEAD to %s", got)
	}

	git(t, root, "commit", "--allow-empty", "-m", "advance HEAD")
	advanced := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	err = controller.ConfirmUndoCommit(context.Background(), second)
	if err == nil || !strings.Contains(err.Error(), "HEAD changed") {
		t.Fatalf("changed-HEAD confirmation error = %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != advanced {
		t.Fatalf("changed-HEAD confirmation moved HEAD to %s", got)
	}

	git(t, root, "reset", "--hard", mergeHead)
	fresh, err := controller.RequestUndoCommit(context.Background())
	if err != nil {
		t.Fatalf("fresh request: %v", err)
	}
	if err := controller.ConfirmUndoCommit(context.Background(), fresh); err != nil {
		t.Fatalf("fresh confirmation: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != firstParent {
		t.Fatalf("confirmed merge undo HEAD = %s, want first parent %s", got, firstParent)
	}
	if got := git(t, root, "show", ":feature.txt"); got != "feature\n" {
		t.Fatalf("confirmed merge undo index = %q, want the merge result staged", got)
	}
}

func TestConfirmUndoCommitIsClearedOnProjectChange(t *testing.T) {
	rootA := t.TempDir()
	git(t, rootA, "init")
	git(t, rootA, "config", "user.name", "bygit tests")
	git(t, rootA, "config", "user.email", "tests@example.invalid")
	writeFile(t, rootA, "base.txt", "base\n")
	git(t, rootA, "add", ".")
	git(t, rootA, "commit", "-m", "base")
	mainBranch := strings.TrimSpace(git(t, rootA, "symbolic-ref", "--short", "HEAD"))
	git(t, rootA, "checkout", "-b", "feature")
	writeFile(t, rootA, "feature.txt", "feature\n")
	git(t, rootA, "add", "feature.txt")
	git(t, rootA, "commit", "-m", "feature")
	git(t, rootA, "checkout", mainBranch)
	git(t, rootA, "merge", "--no-ff", "feature", "-m", "merge feature")
	mergeHead := strings.TrimSpace(git(t, rootA, "rev-parse", "HEAD"))

	rootB := filepath.Join(t.TempDir(), "clone")
	git(t, rootA, "clone", rootA, rootB)

	controller, err := app.OpenProject(rootA)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	confirmation, err := controller.RequestUndoCommit(context.Background())
	if err != nil || !confirmation.Merge {
		t.Fatalf("request = %+v, %v", confirmation, err)
	}

	if err := controller.OpenProject(context.Background(), rootB); err != nil {
		t.Fatalf("open cloned project: %v", err)
	}
	if err := controller.ConfirmUndoCommit(context.Background(), confirmation); err == nil {
		t.Fatal("pending merge undo confirmation survived a project change")
	}
	if got := strings.TrimSpace(git(t, rootB, "rev-parse", "HEAD")); got != mergeHead {
		t.Fatalf("project change accepted a stale confirmation; clone HEAD = %s", got)
	}
}

func TestCommitOptionsComposeWithSuccessfulHooks(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "tracked.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")

	marker := filepath.Join(root, ".git", "hook-order")
	hooks := map[string]string{
		"pre-commit":  fmt.Sprintf("#!/bin/sh\nprintf 'pre-commit\\n' >> %q\n", marker),
		"commit-msg":  fmt.Sprintf("#!/bin/sh\nprintf 'commit-msg\\n' >> %q\n", marker),
		"post-commit": fmt.Sprintf("#!/bin/sh\nprintf 'post-commit\\n' >> %q\n", marker),
	}
	for name, body := range hooks {
		if err := os.WriteFile(filepath.Join(root, ".git", "hooks", name), []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, root, "tracked.txt", "working change\n")
	writeFile(t, root, "untracked.txt", "untracked\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.Commit(context.Background(), app.CommitOptions{Message: "hooked all signed", All: true, SignOff: true}); err != nil {
		t.Fatalf("Commit All+SignOff with successful hooks: %v", err)
	}
	if got := string(mustReadFile(t, marker)); got != "pre-commit\ncommit-msg\npost-commit\n" {
		t.Fatalf("hook order = %q, want pre-commit, commit-msg, post-commit", got)
	}
	if got := git(t, root, "show", "HEAD:tracked.txt"); got != "working change\n" {
		t.Fatalf("hooked commit-all blob = %q", got)
	}
	if got := git(t, root, "status", "--porcelain=v1", "--untracked-files=all"); got != "?? untracked.txt\n" {
		t.Fatalf("hooked commit-all status = %q", got)
	}
	trailer := "Signed-off-by: bygit tests <tests@example.invalid>"
	body := git(t, root, "log", "-1", "--format=%B")
	if !strings.HasSuffix(strings.TrimRight(body, "\n"), trailer) {
		t.Fatalf("hooked signed body = %q", body)
	}

	if err := os.WriteFile(marker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "tracked.txt", "amended working change\n")
	amend := app.CommitOptions{Message: "hooked amended signed", Amend: true, All: true, Empty: true, SignOff: true}
	if err := controller.Commit(context.Background(), amend); err != nil {
		t.Fatalf("Commit Amend+All+Empty+SignOff with successful hooks: %v", err)
	}
	if got := string(mustReadFile(t, marker)); got != "pre-commit\ncommit-msg\npost-commit\n" {
		t.Fatalf("amend hook order = %q, want pre-commit, commit-msg, post-commit", got)
	}
	if got := strings.TrimSpace(git(t, root, "rev-list", "--count", "HEAD")); got != "2" {
		t.Fatalf("composed amend count = %s, want 2", got)
	}
	if got := git(t, root, "show", "HEAD:tracked.txt"); got != "amended working change\n" {
		t.Fatalf("composed amend blob = %q", got)
	}
	body = git(t, root, "log", "-1", "--format=%B")
	if !strings.HasSuffix(strings.TrimRight(body, "\n"), trailer) {
		t.Fatalf("composed amended body = %q", body)
	}
}
