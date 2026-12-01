package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
)

func TestCreateStashSavesSelectedScopeAndRefreshesProject(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "staged.txt", "staged base\n")
	writeFile(t, root, "working.txt", "working base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "staged.txt", "staged edit\n")
	git(t, root, "add", "staged.txt")
	writeFile(t, root, "working.txt", "working edit\n")
	writeFile(t, root, "untracked.txt", "untracked edit\n")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "working.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CreateStash(context.Background(), app.StashOptions{
		Message: "pause agent work", Scope: app.StashAll, IncludeUntracked: true,
	}); err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string]string{"staged.txt": "staged base\n", "working.txt": "working base\n"} {
		if got := string(mustReadFile(t, filepath.Join(root, name))); got != want {
			t.Fatalf("%s after stash = %q, want %q", name, got, want)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "untracked.txt")); !os.IsNotExist(err) {
		t.Fatalf("included untracked file still exists or stat failed: %v", err)
	}
	state := controller.Snapshot()
	if state.Loading || len(state.Changes) != 0 {
		t.Fatalf("Source Control was not refreshed to clean: %+v", state)
	}
	if state.Document.Path != "working.txt" || state.Document.Text != "working base\n" || state.Document.Dirty {
		t.Fatalf("open Text Editor was not refreshed: %+v", state.Document)
	}
	if len(state.Stashes) != 1 || state.Stashes[0].Reference != "stash@{0}" || !strings.Contains(state.Stashes[0].Message, "pause agent work") {
		t.Fatalf("stash list = %+v", state.Stashes)
	}
}

func TestCreateStashCanIncludeOnlyStagedChanges(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "staged.txt", "staged base\n")
	writeFile(t, root, "working.txt", "working base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "staged.txt", "staged edit\n")
	git(t, root, "add", "staged.txt")
	writeFile(t, root, "working.txt", "working edit\n")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.CreateStash(context.Background(), app.StashOptions{
		Message: "only the index", Scope: app.StashStaged,
	}); err != nil {
		t.Fatal(err)
	}

	if got := string(mustReadFile(t, filepath.Join(root, "staged.txt"))); got != "staged base\n" {
		t.Fatalf("staged file was not shelved: %q", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "working.txt"))); got != "working edit\n" {
		t.Fatalf("unstaged file was incorrectly shelved: %q", got)
	}
	state := controller.Snapshot()
	if len(state.Changes) != 1 || state.Changes[0].Path != "working.txt" || state.Changes[0].Area != app.WorkingTree {
		t.Fatalf("remaining Source Control changes = %+v", state.Changes)
	}
	if got := git(t, root, "stash", "show", "--name-only", "stash@{0}"); strings.TrimSpace(got) != "staged.txt" {
		t.Fatalf("stashed paths = %q, want only staged.txt", got)
	}
}

func TestStashSelectionShowsTrackedAndUntrackedDiffs(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "tracked.txt", "before\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "tracked.txt", "after\n")
	writeFile(t, root, "untracked.txt", "new file\n")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.CreateStash(context.Background(), app.StashOptions{Message: "review me", IncludeUntracked: true}); err != nil {
		t.Fatal(err)
	}
	stash := controller.Snapshot().Stashes[0]
	controller.SelectStash(stash)
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.SelectedStash != nil && !s.DiffLoading && s.Diff != nil
	})
	if len(state.StashChanges) != 2 || state.Selected == nil || state.Selected.Area != app.Stashed {
		t.Fatalf("stash selection = %+v, changes = %+v", state.Selected, state.StashChanges)
	}
	if state.Diff.Path != "tracked.txt" || state.Diff.OldText != "before\n" || state.Diff.CurrentText != "after\n" || state.Diff.Editable || state.Diff.Area != app.Stashed {
		t.Fatalf("tracked stash diff = %+v", state.Diff)
	}
	for _, change := range state.StashChanges {
		if change.Path == "untracked.txt" {
			controller.SelectStashChange(change)
		}
	}
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.Path == "untracked.txt"
	})
	if state.Diff.OldText != "" || state.Diff.CurrentText != "new file\n" || state.Diff.Editable {
		t.Fatalf("untracked stash diff = %+v", state.Diff)
	}
}

func TestApplyStashRestoresWorktreeAndIndexAndKeepsEntry(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "tracked.txt", "before\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "tracked.txt", "after\n")
	git(t, root, "add", "tracked.txt")
	writeFile(t, root, "untracked.txt", "new file\n")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "tracked.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CreateStash(context.Background(), app.StashOptions{Message: "restore", IncludeUntracked: true}); err != nil {
		t.Fatal(err)
	}
	stash := controller.Snapshot().Stashes[0]
	if err := controller.ApplyStash(context.Background(), stash); err != nil {
		t.Fatal(err)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "tracked.txt"))); got != "after\n" {
		t.Fatalf("restored tracked text = %q", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "untracked.txt"))); got != "new file\n" {
		t.Fatalf("restored untracked text = %q", got)
	}
	if got := strings.TrimSpace(git(t, root, "diff", "--cached", "--name-only")); got != "tracked.txt" {
		t.Fatalf("restored index paths = %q, want tracked.txt", got)
	}
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 2 && len(s.Stashes) == 1
	})
	if state.Document.Text != "after\n" || state.Document.Dirty {
		t.Fatalf("restored open document = %+v", state.Document)
	}
}

func TestPopStashRestoresChangesAndDropsOnlyThatEntry(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "before\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"first\n", "second\n"} {
		writeFile(t, root, "note.txt", text)
		if err := controller.CreateStash(context.Background(), app.StashOptions{Message: strings.TrimSpace(text)}); err != nil {
			t.Fatal(err)
		}
	}
	first := controller.Snapshot().Stashes[1]
	if err := controller.PopStash(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "first\n" {
		t.Fatalf("popped text = %q", got)
	}
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && len(s.Stashes) == 1
	})
	if state.Stashes[0].Reference != "stash@{0}" || !strings.Contains(state.Stashes[0].Message, "second") {
		t.Fatalf("remaining stash = %+v", state.Stashes)
	}
}

func TestPopStashConflictPreservesEntryAndPublishesRecoveryState(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "note.txt", "from stash\n")
	if err := controller.CreateStash(context.Background(), app.StashOptions{Message: "conflicting"}); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "note.txt", "committed locally\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "conflicting local commit")
	controller.RefreshProject()
	stash := controller.Snapshot().Stashes[0]
	if err := controller.PopStash(context.Background(), stash); err == nil {
		t.Fatal("PopStash succeeded despite a real merge conflict")
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); !strings.Contains(got, "<<<<<<<") || !strings.Contains(got, "from stash") {
		t.Fatalf("conflicted file = %q", got)
	}
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		if s.Loading || len(s.Stashes) != 1 {
			return false
		}
		for _, change := range s.Changes {
			if change.Path == "note.txt" && change.Area == app.Conflicts {
				return true
			}
		}
		return false
	})
	if state.Notification == nil || !strings.Contains(state.Notification.Detail, "CONFLICT") {
		t.Fatalf("conflict diagnostic = %+v", state.Notification)
	}
}

func TestStashDeletionRequiresCurrentConfirmation(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "before\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "note.txt", "saved work\n")
	if err := controller.CreateStash(context.Background(), app.StashOptions{Message: "do not lose"}); err != nil {
		t.Fatal(err)
	}
	stash := controller.Snapshot().Stashes[0]
	confirmation, err := controller.RequestDeleteStash(stash)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(confirmation.Impact, stash.Reference) || !strings.Contains(confirmation.Impact, "cannot be undone") {
		t.Fatalf("deletion impact = %q", confirmation.Impact)
	}
	controller.CancelDeleteStash()
	if err := controller.ConfirmDeleteStash(context.Background(), confirmation); err == nil {
		t.Fatal("canceled confirmation deleted a stash")
	}
	if got := git(t, root, "stash", "list"); !strings.Contains(got, "do not lose") {
		t.Fatalf("canceled deletion changed stash list: %q", got)
	}
	confirmation, err = controller.RequestDeleteStash(stash)
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDeleteStash(context.Background(), confirmation); err != nil {
		t.Fatal(err)
	}
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Stashes) == 0
	})
	if len(state.Changes) != 0 || string(mustReadFile(t, filepath.Join(root, "note.txt"))) != "before\n" {
		t.Fatalf("deletion mutated worktree: %+v", state.Changes)
	}
}

func TestStashCommandsProtectUnsavedDocuments(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "before\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved draft"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CreateStash(context.Background(), app.StashOptions{}); err == nil || !strings.Contains(err.Error(), "unsaved") {
		t.Fatalf("CreateStash error = %v, want unsaved protection", err)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "before\n" {
		t.Fatalf("unsaved draft leaked to disk: %q", got)
	}
	if err := controller.SaveDocument(context.Background()); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "note.txt", "from stash\n")
	if err := controller.CreateStash(context.Background(), app.StashOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("precious draft"); err != nil {
		t.Fatal(err)
	}
	stash := controller.Snapshot().Stashes[0]
	if err := controller.ApplyStash(context.Background(), stash); err == nil || !strings.Contains(err.Error(), "unsaved") {
		t.Fatalf("ApplyStash error = %v, want unsaved protection", err)
	}
	if err := controller.PopStash(context.Background(), stash); err == nil || !strings.Contains(err.Error(), "unsaved") {
		t.Fatalf("PopStash error = %v, want unsaved protection", err)
	}
	if state := controller.Snapshot(); state.Document.Text != "precious draft" || !state.Document.Dirty || len(state.Stashes) != 1 {
		t.Fatalf("unsaved state was not preserved: %+v", state.Document)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "before\n" {
		t.Fatalf("failed restores mutated disk: %q", got)
	}
}

func TestCreateAndApplyStashReloadAnOpenUntrackedFile(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "base.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "scratch.txt", "recoverable\n")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "scratch.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CreateStash(context.Background(), app.StashOptions{IncludeUntracked: true}); err != nil {
		t.Fatal(err)
	}
	if document := controller.Snapshot().Document; document.Path != "scratch.txt" || document.Text != "" || document.Dirty {
		t.Fatalf("document after untracked file was shelved = %+v", document)
	}
	stash := controller.Snapshot().Stashes[0]
	if err := controller.ApplyStash(context.Background(), stash); err != nil {
		t.Fatal(err)
	}
	if document := controller.Snapshot().Document; document.Path != "scratch.txt" || document.Text != "recoverable\n" || document.Dirty {
		t.Fatalf("document after untracked file was restored = %+v", document)
	}
}

func TestApplyStashReloadsAnOpenFileDeletedByRecovery(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "delete.txt", "delete me\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "delete.txt"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "delete.txt")); err != nil {
		t.Fatal(err)
	}
	if err := controller.CreateStash(context.Background(), app.StashOptions{}); err != nil {
		t.Fatal(err)
	}
	stash := controller.Snapshot().Stashes[0]
	if err := controller.ApplyStash(context.Background(), stash); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "delete.txt")); !os.IsNotExist(err) {
		t.Fatalf("restored deletion did not remove file: %v", err)
	}
	if document := controller.Snapshot().Document; document.Path != "delete.txt" || document.Text != "" || document.Dirty {
		t.Fatalf("document after restored deletion = %+v", document)
	}
}

func TestRefreshSourceControlReloadsExternalStashChanges(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "before\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "note.txt", "external stash\n")
	git(t, root, "stash", "push", "-m", "created outside")
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Stashes) == 1 && len(s.Changes) == 0
	})
	if !strings.Contains(state.Stashes[0].Message, "created outside") {
		t.Fatalf("externally refreshed stashes = %+v", state.Stashes)
	}
}

func stashDropAllProject(t *testing.T) (*app.Controller, string) {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		controller.Close()
		t.Fatal(err)
	}
	return controller, root
}

func seedStashesForDropAll(t *testing.T, controller *app.Controller, root string) {
	t.Helper()
	for _, message := range []string{"first", "second", "third"} {
		writeFile(t, root, "note.txt", message+"\n")
		if err := controller.CreateStash(context.Background(), app.StashOptions{Message: message}); err != nil {
			t.Fatal(err)
		}
	}
	if got := len(controller.Snapshot().Stashes); got != 3 {
		t.Fatalf("seeded stash count = %d, want 3", got)
	}
}

type cancelAfterContext struct {
	context.Context
	checks    int
	failAfter int
}

func (c *cancelAfterContext) Err() error {
	c.checks++
	if c.checks >= c.failAfter {
		return context.Canceled
	}
	return nil
}

func TestDeleteAllStashesRejectsEmptyList(t *testing.T) {
	controller, _ := stashDropAllProject(t)
	defer controller.Close()
	if _, err := controller.RequestDeleteAllStashes(); err == nil || !strings.Contains(err.Error(), "no stashes") {
		t.Fatalf("RequestDeleteAllStashes with an empty list = %v", err)
	}
}

func TestDeleteAllStashesRequiresDefaultSafeConfirmation(t *testing.T) {
	controller, root := stashDropAllProject(t)
	defer controller.Close()
	seedStashesForDropAll(t, controller, root)

	confirmation, err := controller.RequestDeleteAllStashes()
	if err != nil {
		t.Fatal(err)
	}
	if confirmation.Count != 3 || !strings.Contains(confirmation.Impact, "all 3") || !strings.Contains(confirmation.Impact, "cannot be undone") {
		t.Fatalf("drop-all confirmation = %+v", confirmation)
	}
	controller.CancelDeleteAllStashes()
	if err := controller.ConfirmDeleteAllStashes(context.Background(), confirmation); err == nil {
		t.Fatal("canceled drop-all confirmation deleted stashes")
	}
	if got := strings.Fields(git(t, root, "stash", "list", "--format=%gd")); len(got) != 3 {
		t.Fatalf("canceled drop-all changed the stash list: %v", got)
	}

	confirmation, err = controller.RequestDeleteAllStashes()
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDeleteAllStashes(context.Background(), confirmation); err != nil {
		t.Fatal(err)
	}
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Stashes) == 0 && s.Notification != nil && s.Notification.Summary == "All stashes deleted"
	})
	if state.Notification == nil || !state.Notification.Success {
		t.Fatalf("drop-all notification = %+v", state.Notification)
	}
	if len(state.Changes) != 0 {
		t.Fatalf("drop-all mutated the worktree: %+v", state.Changes)
	}
	if got := strings.TrimSpace(git(t, root, "stash", "list")); got != "" {
		t.Fatalf("real Git stash list after drop-all = %q", got)
	}
	if err := controller.ConfirmDeleteAllStashes(context.Background(), confirmation); err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("reused drop-all confirmation = %v", err)
	}
}

func TestDeleteAllStashesRejectsChangedList(t *testing.T) {
	controller, root := stashDropAllProject(t)
	defer controller.Close()
	seedStashesForDropAll(t, controller, root)
	confirmation, err := controller.RequestDeleteAllStashes()
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "note.txt", "external\n")
	git(t, root, "stash", "push", "-m", "created outside")
	controller.RefreshSourceControl()
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Stashes) == 4
	})
	if err := controller.ConfirmDeleteAllStashes(context.Background(), confirmation); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("stale drop-all confirmation = %v", err)
	}
	if got := strings.Fields(git(t, root, "stash", "list", "--format=%gd")); len(got) != 4 {
		t.Fatalf("stale drop-all deleted entries: %v", got)
	}
	if err := controller.ConfirmDeleteAllStashes(context.Background(), confirmation); err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("stale drop-all confirmation stayed pending: %v", err)
	}
}

func TestDeleteAllStashesReportsPartialDeletion(t *testing.T) {
	controller, root := stashDropAllProject(t)
	defer controller.Close()
	seedStashesForDropAll(t, controller, root)
	confirmation, err := controller.RequestDeleteAllStashes()
	if err != nil {
		t.Fatal(err)
	}
	ctx := &cancelAfterContext{Context: context.Background(), failAfter: 2}
	err = controller.ConfirmDeleteAllStashes(ctx, confirmation)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("partial drop-all error = %v, want context.Canceled", err)
	}
	if !strings.Contains(err.Error(), "1 of 3 stashes deleted") || !strings.Contains(err.Error(), "Remaining:") {
		t.Fatalf("partial drop-all detail = %v", err)
	}
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Stashes) == 2 && s.Notification != nil && s.Notification.Summary == "Could not delete all stashes"
	})
	if state.Notification.Success || state.Notification.Detail == "" {
		t.Fatalf("partial drop-all notification = %+v", state.Notification)
	}
	if len(state.Stashes) != 2 || !strings.Contains(state.Stashes[0].Message, "third") || !strings.Contains(state.Stashes[1].Message, "second") {
		t.Fatalf("remaining stashes = %+v", state.Stashes)
	}
	if !strings.Contains(state.Notification.Detail, "second") || !strings.Contains(state.Notification.Detail, "third") || strings.Contains(state.Notification.Detail, "first") {
		t.Fatalf("partial drop-all did not report remaining stashes: %q", state.Notification.Detail)
	}
	if got := strings.Fields(git(t, root, "stash", "list", "--format=%gd")); len(got) != 2 {
		t.Fatalf("real Git stash count after partial drop-all = %v", got)
	}
	if err := controller.ConfirmDeleteAllStashes(context.Background(), confirmation); err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("partial drop-all confirmation was reusable: %v", err)
	}
}

func TestDeleteAllStashesLeavesWorktreeAndIndexUntouched(t *testing.T) {
	controller, root := stashDropAllProject(t)
	defer controller.Close()
	seedStashesForDropAll(t, controller, root)
	writeFile(t, root, "note.txt", "staged\n")
	git(t, root, "add", "note.txt")
	writeFile(t, root, "note.txt", "worktree\n")
	writeFile(t, root, "untracked.txt", "untracked\n")
	headBefore := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	statusBefore := git(t, root, "status", "--porcelain=v1")

	confirmation, err := controller.RequestDeleteAllStashes()
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDeleteAllStashes(context.Background(), confirmation); err != nil {
		t.Fatal(err)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "worktree\n" {
		t.Fatalf("drop-all changed the working file: %q", got)
	}
	if got := git(t, root, "show", ":note.txt"); got != "staged\n" {
		t.Fatalf("drop-all changed the index: %q", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "untracked.txt"))); got != "untracked\n" {
		t.Fatalf("drop-all changed the untracked file: %q", got)
	}
	if got := git(t, root, "status", "--porcelain=v1"); got != statusBefore {
		t.Fatalf("drop-all changed the worktree status: %q want %q", got, statusBefore)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != headBefore {
		t.Fatalf("drop-all moved HEAD: %q want %q", got, headBefore)
	}
	if got := strings.TrimSpace(git(t, root, "stash", "list")); got != "" {
		t.Fatalf("drop-all left stashes: %q", got)
	}
}
