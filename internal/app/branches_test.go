package app_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bygit/internal/app"
)

func TestCreateBranchAddsRealRefWithoutSwitchingCurrentBranch(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	current := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.CreateBranch(context.Background(), "feature"); err != nil {
		t.Fatalf("CreateBranch: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "branch", "--show-current")); got != current {
		t.Fatalf("CreateBranch switched current branch to %q", got)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "feature")); got != strings.TrimSpace(git(t, root, "rev-parse", "HEAD")) {
		t.Fatalf("feature ref = %q, want HEAD", got)
	}
	state := controller.SourceControlState()
	if state.CurrentBranch != current {
		t.Fatalf("CurrentBranch = %q, want %q", state.CurrentBranch, current)
	}
	var feature, currentBranch *app.Branch
	for i := range state.Branches {
		branch := &state.Branches[i]
		if branch.Name == "feature" {
			feature = branch
		}
		if branch.Name == current {
			currentBranch = branch
		}
	}
	if feature == nil || feature.Current || currentBranch == nil || !currentBranch.Current {
		t.Fatalf("branch state = %+v", state.Branches)
	}
}

func TestSwitchBranchReloadsCleanDocumentsAndClosesMissingTabs(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature")
	git(t, root, "checkout", main)
	writeFile(t, root, "main-only.txt", "main\n")
	git(t, root, "add", "main-only.txt")
	git(t, root, "commit", "-m", "main only")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "main-only.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.ShowProjectHistory(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenCommitDiff(context.Background(), strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))); err != nil {
		t.Fatal(err)
	}

	if err := controller.SwitchBranch(context.Background(), "feature"); err != nil {
		t.Fatalf("SwitchBranch: %v", err)
	}
	state := controller.Snapshot()
	if state.CurrentBranch != "feature" || state.Document.Text != "feature\n" || state.Document.Dirty {
		t.Fatalf("switched state = branch %q, document %+v", state.CurrentBranch, state.Document)
	}
	if len(state.Documents) != 1 || state.Documents[0].Path != "note.txt" {
		t.Fatalf("open tabs after switch = %+v", state.Documents)
	}
	if state.History != nil || state.HistoryPath != "" || state.Version != nil || state.CommitDiff != nil {
		t.Fatalf("switch retained stale history view: %+v", state)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "feature\n" {
		t.Fatalf("switched disk contents = %q", got)
	}
}

func TestSwitchBranchRejectsUnsavedEditorsBeforeRunningGit(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	writeFile(t, root, "other.txt", "other\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature")
	git(t, root, "checkout", main)
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("precious unsaved draft"); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "other.txt"); err != nil {
		t.Fatal(err)
	}

	err = controller.SwitchBranch(context.Background(), "feature")
	if err == nil || !strings.Contains(err.Error(), "unsaved") {
		t.Fatalf("SwitchBranch with an inactive dirty editor error = %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "branch", "--show-current")); got != main {
		t.Fatalf("rejected switch changed HEAD to %q", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "base\n" {
		t.Fatalf("rejected switch changed disk to %q", got)
	}
	if err := controller.SelectDocument("note.txt"); err != nil {
		t.Fatal(err)
	}
	if got := controller.Snapshot().Document; got.Text != "precious unsaved draft" || !got.Dirty {
		t.Fatalf("rejected switch lost draft: %+v", got)
	}
}

func TestRenameCurrentBranchPreservesUpstreamAndRefreshesState(t *testing.T) {
	parent := t.TempDir()
	remote := filepath.Join(parent, "remote.git")
	root := filepath.Join(parent, "work")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, parent, "init", "--bare", remote)
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	current := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "remote", "add", "origin", remote)
	git(t, root, "push", "-u", "origin", current)
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.RenameBranch(context.Background(), current, "renamed"); err != nil {
		t.Fatalf("RenameBranch: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "branch", "--show-current")); got != "renamed" {
		t.Fatalf("current branch = %q, want renamed", got)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "--abbrev-ref", "renamed@{upstream}")); got != "origin/"+current {
		t.Fatalf("renamed upstream = %q", got)
	}
	state := controller.SourceControlState()
	if state.CurrentBranch != "renamed" {
		t.Fatalf("CurrentBranch = %q", state.CurrentBranch)
	}
	for _, branch := range state.Branches {
		if branch.Name == current {
			t.Fatalf("old branch remains in state: %+v", state.Branches)
		}
		if branch.Name == "renamed" && branch.Upstream != "origin/"+current {
			t.Fatalf("renamed branch state = %+v", branch)
		}
	}
}

func TestDeleteBranchConfirmationIsCancelableAndNeverForcesDeletion(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "branch", "merged")
	git(t, root, "checkout", "-b", "unmerged")
	writeFile(t, root, "note.txt", "unmerged\n")
	git(t, root, "commit", "-am", "unmerged")
	git(t, root, "checkout", main)
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	confirmation, err := controller.RequestDeleteBranch("merged")
	if err != nil {
		t.Fatalf("RequestDeleteBranch: %v", err)
	}
	if confirmation.Name != "merged" || !strings.Contains(confirmation.Impact, "fully merged") {
		t.Fatalf("delete confirmation = %+v", confirmation)
	}
	git(t, root, "rev-parse", "--verify", "refs/heads/merged")
	controller.CancelDeleteBranch()
	if err := controller.ConfirmDeleteBranch(context.Background(), confirmation); err == nil {
		t.Fatal("cancelled confirmation still authorized deletion")
	}
	git(t, root, "rev-parse", "--verify", "refs/heads/merged")

	confirmation, err = controller.RequestDeleteBranch("merged")
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDeleteBranch(context.Background(), confirmation); err != nil {
		t.Fatalf("ConfirmDeleteBranch merged: %v", err)
	}
	if output, err := exec.Command("git", "-C", root, "rev-parse", "--verify", "refs/heads/merged").CombinedOutput(); err == nil {
		t.Fatalf("merged ref still exists: %s", output)
	}

	confirmation, err = controller.RequestDeleteBranch("unmerged")
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDeleteBranch(context.Background(), confirmation); err == nil {
		t.Fatal("safe deletion removed an unmerged branch")
	}
	git(t, root, "rev-parse", "--verify", "refs/heads/unmerged")
	notification := controller.SourceControlState().Notification
	if notification == nil || notification.Success || !strings.Contains(notification.Detail, "not fully merged") {
		t.Fatalf("unmerged deletion diagnostic = %+v", notification)
	}

	confirmation, err = controller.RequestDeleteBranch(main)
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDeleteBranch(context.Background(), confirmation); err == nil {
		t.Fatal("deleted the current branch")
	}
	git(t, root, "rev-parse", "--verify", "refs/heads/"+main)
}

func TestHistoryUsesRealGitAndFiltersFileCommits(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "one\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "first note")
	first := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	writeFile(t, root, "other.txt", "other\n")
	git(t, root, "add", "other.txt")
	git(t, root, "commit", "-m", "other file")
	writeFile(t, root, "note.txt", "two\n")
	git(t, root, "commit", "-am", "second note")
	third := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.ShowProjectHistory(context.Background()); err != nil {
		t.Fatalf("ShowProjectHistory: %v", err)
	}
	history := controller.SourceControlState().History
	if len(history) != 3 || history[0].Hash != third || history[2].Hash != first {
		t.Fatalf("project history = %+v", history)
	}
	if history[0].Subject != "second note" || history[0].Author != "bygit tests" || history[0].Date == "" {
		t.Fatalf("latest commit metadata = %+v", history[0])
	}
	if err := controller.ShowFileHistory(context.Background(), "note.txt"); err != nil {
		t.Fatalf("ShowFileHistory: %v", err)
	}
	state := controller.SourceControlState()
	if state.HistoryPath != "note.txt" || len(state.History) != 2 || state.History[0].Hash != third || state.History[1].Hash != first {
		t.Fatalf("file history = path %q, %+v", state.HistoryPath, state.History)
	}
	if err := controller.ShowFileHistory(context.Background(), "other.txt"); err != nil {
		t.Fatal(err)
	}
	if history := controller.SourceControlState().History; len(history) != 1 || history[0].Subject != "other file" {
		t.Fatalf("other file history = %+v", history)
	}
}

func TestHistoryOpensImmutableVersionAndRealCommitDiffWithoutChangingWorktree(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "one\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "first note")
	first := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	writeFile(t, root, "note.txt", "two\n")
	git(t, root, "commit", "-am", "second note")
	second := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.ShowFileHistory(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}

	if err := controller.OpenHistoryVersion(context.Background(), first, "note.txt"); err != nil {
		t.Fatalf("OpenHistoryVersion: %v", err)
	}
	state := controller.SourceControlState()
	if state.Version == nil || state.Version.Commit != first || state.Version.Path != "note.txt" || state.Version.Text != "one\n" {
		t.Fatalf("opened version = %+v", state.Version)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "two\n" {
		t.Fatalf("opening version changed disk to %q", got)
	}
	if state.Document.Path != "" || state.Document.Dirty {
		t.Fatalf("opening version changed editor: %+v", state.Document)
	}

	if err := controller.OpenCommitDiff(context.Background(), second); err != nil {
		t.Fatalf("OpenCommitDiff: %v", err)
	}
	state = controller.SourceControlState()
	if state.CommitDiff == nil || state.CommitDiff.Commit != second || !strings.Contains(state.CommitDiff.Patch, "-one") || !strings.Contains(state.CommitDiff.Patch, "+two") {
		t.Fatalf("commit diff = %+v", state.CommitDiff)
	}
	if state.Version != nil {
		t.Fatal("version and commit diff are unexpectedly active together")
	}
	if err := controller.OpenHistoryVersion(context.Background(), first, "note.txt"); err != nil {
		t.Fatal(err)
	}
	if controller.SourceControlState().CommitDiff != nil {
		t.Fatal("opening a version left the previous commit diff active")
	}
}

func TestRefreshSourceControlLoadsCurrentBranch(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	current := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	deadline := time.Now().Add(10 * time.Second)
	for {
		state := controller.SourceControlState()
		if !state.Loading {
			if state.CurrentBranch != current {
				t.Fatalf("CurrentBranch after refresh = %q, want %q", state.CurrentBranch, current)
			}
			if len(state.Branches) != 1 || !state.Branches[0].Current {
				t.Fatalf("Branches after refresh = %+v", state.Branches)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("Source Control refresh did not finish")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestSwitchBranchPreservesExternalChangeConflict(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature")
	git(t, root, "checkout", main)
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("local draft\n"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "note.txt", "external main\n")
	controller.RefreshProject()
	state := waitForExternalChange(t, controller, func(state app.State) bool {
		return state.Document.ExternalChangePending
	})
	if state.ExternalChangeNotification == nil {
		t.Fatal("external conflict was not reported")
	}

	if err := controller.SwitchBranch(context.Background(), "feature"); err == nil {
		t.Fatal("branch switch overwrote an External Change conflict")
	}
	state = controller.SourceControlState()
	if state.Document.Text != "local draft\n" || !state.Document.Dirty || !state.Document.ExternalChangePending {
		t.Fatalf("external conflict was not preserved: %+v", state.Document)
	}
	if state.ExternalChangeNotification == nil {
		t.Fatal("rejected switch hid the External Change diagnostic")
	}
	if got := strings.TrimSpace(git(t, root, "branch", "--show-current")); got != main {
		t.Fatalf("rejected switch changed HEAD to %q", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "external main\n" {
		t.Fatalf("rejected switch changed external disk content to %q", got)
	}
}

func TestBranchDeleteConfirmationCannotCrossProjects(t *testing.T) {
	newRepository := func() string {
		root := t.TempDir()
		git(t, root, "init")
		git(t, root, "config", "user.name", "bygit tests")
		git(t, root, "config", "user.email", "tests@example.invalid")
		writeFile(t, root, "note.txt", "base\n")
		git(t, root, "add", "note.txt")
		git(t, root, "commit", "-m", "base")
		git(t, root, "branch", "merged")
		return root
	}
	first := newRepository()
	second := newRepository()
	controller, err := app.OpenProject(first)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	confirmation, err := controller.RequestDeleteBranch("merged")
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenProject(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDeleteBranch(context.Background(), confirmation); err == nil {
		t.Fatal("confirmation from the first Project deleted a branch in the second")
	}
	git(t, second, "rev-parse", "--verify", "refs/heads/merged")
}

func TestSwitchBranchClosesDocumentThatIsNoLongerAFileAndReportsWhy(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	if err := os.Remove(filepath.Join(root, "note.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "note.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "note.txt/child.txt", "child\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-m", "replace file with directory")
	git(t, root, "checkout", main)
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.SwitchBranch(context.Background(), "feature"); err != nil {
		t.Fatal(err)
	}
	state := controller.Snapshot()
	if len(state.Documents) != 0 || state.Document.Path != "" {
		t.Fatalf("non-file document survived switch: %+v", state.Documents)
	}
	if state.Notification == nil || !strings.Contains(state.Notification.Detail, "note.txt") {
		t.Fatalf("switch notification = %+v, documents = %+v, want reload diagnostic", state.Notification, state.Documents)
	}
}
