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

func TestHistoryOperationsRequireAnOpenProject(t *testing.T) {
	controller := app.NewController()
	defer controller.Close()
	if err := controller.CherryPick(context.Background(), "definitely-not-a-commit"); !errors.Is(err, app.ErrNoProject) {
		t.Fatalf("cherry-pick without Project error = %v, want ErrNoProject", err)
	}
	if _, err := controller.RequestRebase("main"); !errors.Is(err, app.ErrNoProject) {
		t.Fatalf("rebase without Project error = %v, want ErrNoProject", err)
	}
}

func TestCherryPickAppliesCommitAndRefreshesOpenDocumentAndSourceControl(t *testing.T) {
	root := newHistoryRepository(t)
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature change")
	feature := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", main)

	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}

	if err := controller.CherryPick(context.Background(), feature); err != nil {
		t.Fatalf("CherryPick: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "log", "-1", "--format=%s")); got != "feature change" {
		t.Fatalf("latest commit = %q", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "feature\n" {
		t.Fatalf("worktree note = %q", got)
	}
	state := controller.SourceControlState()
	if state.Document.Text != "feature\n" || state.Document.Dirty {
		t.Fatalf("open document was not refreshed: %+v", state.Document)
	}
	if len(state.Changes) != 0 {
		t.Fatalf("Source Control changes = %+v", state.Changes)
	}
}

func TestCherryPickConflictPublishesPausedOperationAndReloadsConflictDocument(t *testing.T) {
	root := newHistoryRepository(t)
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature change")
	feature := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", main)
	writeFile(t, root, "note.txt", "main\n")
	git(t, root, "commit", "-am", "main change")

	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}

	if err := controller.CherryPick(context.Background(), feature); err == nil {
		t.Fatal("conflicting CherryPick unexpectedly succeeded")
	}
	state := controller.SourceControlState()
	if state.Operation == nil || state.Operation.Kind != app.OperationCherryPick || !state.Operation.Paused {
		t.Fatalf("paused operation = %+v", state.Operation)
	}
	if state.Operation.Commit != feature || state.Operation.Subject != "feature change" {
		t.Fatalf("operation commit = %+v, want %s feature change", state.Operation, feature)
	}
	if len(state.Changes) != 1 || state.Changes[0].Path != "note.txt" || state.Changes[0].Area != app.Conflicts {
		t.Fatalf("conflict changes = %+v", state.Changes)
	}
	if !strings.Contains(state.Document.Text, "<<<<<<< HEAD") || state.Document.Dirty {
		t.Fatalf("conflict document = %+v", state.Document)
	}
	if state.Notification == nil || state.Notification.Success || !strings.Contains(state.Notification.Detail, "CONFLICT") {
		t.Fatalf("conflict diagnostic = %+v", state.Notification)
	}
}

func TestCherryPickContinuesAfterConflictResolutionThroughSourceControl(t *testing.T) {
	root := newHistoryRepository(t)
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature change")
	feature := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", main)
	writeFile(t, root, "note.txt", "main\n")
	git(t, root, "commit", "-am", "main change")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CherryPick(context.Background(), feature); err == nil {
		t.Fatal("conflicting CherryPick unexpectedly succeeded")
	}

	writeFile(t, root, "note.txt", "resolved\n")
	if err := controller.StageChange(context.Background(), app.Change{Path: "note.txt", Area: app.Conflicts}); err != nil {
		t.Fatalf("StageChange conflict resolution: %v", err)
	}
	if err := controller.ContinueCherryPick(context.Background()); err != nil {
		t.Fatalf("ContinueCherryPick: %v", err)
	}
	state := controller.SourceControlState()
	if state.Operation != nil || len(state.Changes) != 0 {
		t.Fatalf("continued state = operation %+v, changes %+v", state.Operation, state.Changes)
	}
	if state.Document.Text != "resolved\n" || state.Document.Dirty {
		t.Fatalf("continued document = %+v", state.Document)
	}
	if got := strings.TrimSpace(git(t, root, "log", "-1", "--format=%s")); got != "feature change" {
		t.Fatalf("continued commit subject = %q", got)
	}
}

func TestSkipCherryPickDiscardsOnlyPausedCommitAndRefreshesState(t *testing.T) {
	root := newHistoryRepository(t)
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature change")
	feature := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", main)
	writeFile(t, root, "note.txt", "main\n")
	git(t, root, "commit", "-am", "main change")
	mainHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CherryPick(context.Background(), feature); err == nil {
		t.Fatal("conflicting CherryPick unexpectedly succeeded")
	}

	if err := controller.SkipCherryPick(context.Background()); err != nil {
		t.Fatalf("SkipCherryPick: %v", err)
	}
	state := controller.SourceControlState()
	if state.Operation != nil || len(state.Changes) != 0 || state.Document.Text != "main\n" {
		t.Fatalf("skipped state = operation %+v, changes %+v, document %+v", state.Operation, state.Changes, state.Document)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != mainHead {
		t.Fatalf("HEAD after skip = %s, want %s", got, mainHead)
	}
}

func TestAbortCherryPickRestoresOriginalHeadAndKeepsUntrackedWork(t *testing.T) {
	root := newHistoryRepository(t)
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature change")
	feature := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", main)
	writeFile(t, root, "note.txt", "main\n")
	git(t, root, "commit", "-am", "main change")
	mainHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	writeFile(t, root, "untracked.txt", "keep me\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CherryPick(context.Background(), feature); err == nil {
		t.Fatal("conflicting CherryPick unexpectedly succeeded")
	}
	writeFile(t, root, "note.txt", "saved conflict resolution\n")

	if err := controller.AbortCherryPick(context.Background()); err != nil {
		t.Fatalf("AbortCherryPick: %v", err)
	}
	state := controller.SourceControlState()
	if state.Operation != nil || state.Document.Text != "main\n" || state.Document.Dirty {
		t.Fatalf("aborted state = operation %+v, document %+v", state.Operation, state.Document)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != mainHead {
		t.Fatalf("HEAD after abort = %s, want %s", got, mainHead)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "untracked.txt"))); got != "keep me\n" {
		t.Fatalf("untracked work after abort = %q", got)
	}
}

func TestCherryPickRejectsInactiveUnsavedEditorWithoutChangingRepository(t *testing.T) {
	root := newHistoryRepository(t)
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature change")
	feature := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", main)
	writeFile(t, root, "other.txt", "other\n")
	git(t, root, "add", "other.txt")
	git(t, root, "commit", "-m", "other")
	head := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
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

	err = controller.CherryPick(context.Background(), feature)
	if err == nil || !strings.Contains(err.Error(), "unsaved") || !strings.Contains(err.Error(), "note.txt") {
		t.Fatalf("CherryPick with inactive dirty editor error = %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != head {
		t.Fatalf("rejected cherry-pick changed HEAD to %s", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "base\n" {
		t.Fatalf("rejected cherry-pick changed disk to %q", got)
	}
	if err := controller.SelectDocument("note.txt"); err != nil {
		t.Fatal(err)
	}
	if got := controller.Snapshot().Document; got.Text != "precious unsaved draft" || !got.Dirty {
		t.Fatalf("rejected cherry-pick lost draft: %+v", got)
	}
}

func TestRebaseRequiresCancelableConfirmationAndReplaysCommitOntoTarget(t *testing.T) {
	root := newHistoryRepository(t)
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature change")
	git(t, root, "checkout", main)
	writeFile(t, root, "main.txt", "main\n")
	git(t, root, "add", "main.txt")
	git(t, root, "commit", "-m", "main change")
	mainHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", "feature")
	featureHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}

	confirmation, err := controller.RequestRebase(main)
	if err != nil {
		t.Fatalf("RequestRebase: %v", err)
	}
	if confirmation.Target != main || !strings.Contains(confirmation.Impact, "rewrite") {
		t.Fatalf("rebase confirmation = %+v", confirmation)
	}
	controller.CancelRebase()
	if err := controller.ConfirmRebase(context.Background(), confirmation); err == nil {
		t.Fatal("cancelled rebase confirmation still authorized history rewrite")
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != featureHead {
		t.Fatalf("cancelled rebase changed HEAD to %s", got)
	}

	confirmation, err = controller.RequestRebase(main)
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmRebase(context.Background(), confirmation); err != nil {
		t.Fatalf("ConfirmRebase: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD^")); got != mainHead {
		t.Fatalf("rebased parent = %s, want main %s", got, mainHead)
	}
	if got := strings.TrimSpace(git(t, root, "log", "-1", "--format=%s")); got != "feature change" {
		t.Fatalf("rebased subject = %q", got)
	}
	state := controller.SourceControlState()
	if state.CurrentBranch != "feature" || state.Operation != nil || len(state.Changes) != 0 {
		t.Fatalf("rebased state = branch %q, operation %+v, changes %+v", state.CurrentBranch, state.Operation, state.Changes)
	}
	if state.Document.Text != "feature\n" || state.Document.Dirty {
		t.Fatalf("rebased document = %+v", state.Document)
	}
}

func TestRebaseConflictPublishesPausedStepAndReloadsConflictDocument(t *testing.T) {
	root := newHistoryRepository(t)
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature change")
	featureHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", main)
	writeFile(t, root, "note.txt", "main\n")
	git(t, root, "commit", "-am", "main change")
	git(t, root, "checkout", "feature")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	confirmation, err := controller.RequestRebase(main)
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmRebase(context.Background(), confirmation); err == nil {
		t.Fatal("conflicting rebase unexpectedly succeeded")
	}
	state := controller.SourceControlState()
	if state.Operation == nil || state.Operation.Kind != app.OperationRebase || !state.Operation.Paused {
		t.Fatalf("rebase operation = %+v", state.Operation)
	}
	if state.Operation.Commit != featureHead || state.Operation.Subject != "feature change" || state.Operation.Step != 1 || state.Operation.Total != 1 {
		t.Fatalf("rebase details = %+v", state.Operation)
	}
	if len(state.Changes) != 1 || state.Changes[0].Path != "note.txt" || state.Changes[0].Area != app.Conflicts {
		t.Fatalf("rebase conflicts = %+v", state.Changes)
	}
	if !strings.Contains(state.Document.Text, "<<<<<<<") || state.Document.Dirty {
		t.Fatalf("rebase conflict document = %+v", state.Document)
	}
}

func TestRebaseContinuesAfterConflictResolutionAndPublishesRewrittenHead(t *testing.T) {
	root := newHistoryRepository(t)
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature change")
	git(t, root, "checkout", main)
	writeFile(t, root, "note.txt", "main\n")
	git(t, root, "commit", "-am", "main change")
	mainHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", "feature")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	confirmation, err := controller.RequestRebase(main)
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmRebase(context.Background(), confirmation); err == nil {
		t.Fatal("conflicting rebase unexpectedly succeeded")
	}
	writeFile(t, root, "note.txt", "resolved rebase\n")
	if err := controller.StageChange(context.Background(), app.Change{Path: "note.txt", Area: app.Conflicts}); err != nil {
		t.Fatalf("StageChange: %v", err)
	}

	if err := controller.ContinueRebase(context.Background()); err != nil {
		t.Fatalf("ContinueRebase: %v", err)
	}
	state := controller.SourceControlState()
	if state.Operation != nil || len(state.Changes) != 0 || state.CurrentBranch != "feature" {
		t.Fatalf("continued rebase state = branch %q, operation %+v, changes %+v", state.CurrentBranch, state.Operation, state.Changes)
	}
	if state.Document.Text != "resolved rebase\n" || state.Document.Dirty {
		t.Fatalf("continued rebase document = %+v", state.Document)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD^")); got != mainHead {
		t.Fatalf("continued rebase parent = %s, want %s", got, mainHead)
	}
	if got := strings.TrimSpace(git(t, root, "log", "-1", "--format=%s")); got != "feature change" {
		t.Fatalf("continued rebase subject = %q", got)
	}
}

func TestSkipRebaseOmitsPausedCommitAndReturnsBranchToTarget(t *testing.T) {
	root := newHistoryRepository(t)
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature change")
	git(t, root, "checkout", main)
	writeFile(t, root, "note.txt", "main\n")
	git(t, root, "commit", "-am", "main change")
	mainHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", "feature")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	confirmation, err := controller.RequestRebase(main)
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmRebase(context.Background(), confirmation); err == nil {
		t.Fatal("conflicting rebase unexpectedly succeeded")
	}

	if err := controller.SkipRebase(context.Background()); err != nil {
		t.Fatalf("SkipRebase: %v", err)
	}
	state := controller.SourceControlState()
	if state.Operation != nil || state.CurrentBranch != "feature" || state.Document.Text != "main\n" || state.Document.Dirty {
		t.Fatalf("skipped rebase state = branch %q, operation %+v, document %+v", state.CurrentBranch, state.Operation, state.Document)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != mainHead {
		t.Fatalf("HEAD after rebase skip = %s, want %s", got, mainHead)
	}
}

func TestAbortRebaseRestoresOriginalBranchHeadAndKeepsUntrackedWork(t *testing.T) {
	root := newHistoryRepository(t)
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature change")
	featureHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", main)
	writeFile(t, root, "note.txt", "main\n")
	git(t, root, "commit", "-am", "main change")
	git(t, root, "checkout", "feature")
	writeFile(t, root, "untracked.txt", "keep me\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	confirmation, err := controller.RequestRebase(main)
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmRebase(context.Background(), confirmation); err == nil {
		t.Fatal("conflicting rebase unexpectedly succeeded")
	}
	writeFile(t, root, "note.txt", "saved conflict resolution\n")

	if err := controller.AbortRebase(context.Background()); err != nil {
		t.Fatalf("AbortRebase: %v", err)
	}
	state := controller.SourceControlState()
	if state.Operation != nil || state.CurrentBranch != "feature" || state.Document.Text != "feature\n" || state.Document.Dirty {
		t.Fatalf("aborted rebase state = branch %q, operation %+v, document %+v", state.CurrentBranch, state.Operation, state.Document)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != featureHead {
		t.Fatalf("HEAD after rebase abort = %s, want %s", got, featureHead)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "untracked.txt"))); got != "keep me\n" {
		t.Fatalf("untracked work after rebase abort = %q", got)
	}
}

func TestHistoryOperationStartPreservesDirtyAndStagedWork(t *testing.T) {
	for _, operation := range []string{"cherry-pick", "rebase"} {
		for _, staged := range []bool{false, true} {
			name := operation + "/working-tree"
			if staged {
				name = operation + "/index"
			}
			t.Run(name, func(t *testing.T) {
				root := newHistoryRepository(t)
				main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
				writeFile(t, root, "note.txt", "main\n")
				git(t, root, "commit", "-am", "main change")
				mainHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
				git(t, root, "checkout", "-b", "feature", "HEAD^")
				writeFile(t, root, "note.txt", "feature\n")
				git(t, root, "commit", "-am", "feature change")
				featureHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
				writeFile(t, root, "note.txt", "precious dirty work\n")
				if staged {
					git(t, root, "add", "note.txt")
				}
				controller, err := app.OpenProject(root)
				if err != nil {
					t.Fatal(err)
				}
				defer controller.Close()

				if operation == "cherry-pick" {
					err = controller.CherryPick(context.Background(), mainHead)
				} else {
					var confirmation app.RebaseConfirmation
					confirmation, err = controller.RequestRebase(main)
					if err == nil {
						err = controller.ConfirmRebase(context.Background(), confirmation)
					}
				}
				if err == nil {
					t.Fatal("history operation unexpectedly accepted dirty work")
				}
				if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != featureHead {
					t.Fatalf("rejected operation changed HEAD to %s", got)
				}
				if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "precious dirty work\n" {
					t.Fatalf("rejected operation changed dirty work to %q", got)
				}
				state := controller.SourceControlState()
				if state.Operation != nil || len(state.Changes) != 1 || state.Changes[0].Path != "note.txt" {
					t.Fatalf("rejected operation state = operation %+v, changes %+v", state.Operation, state.Changes)
				}
				wantArea := app.WorkingTree
				if staged {
					wantArea = app.Staged
				}
				if state.Changes[0].Area != wantArea {
					t.Fatalf("preserved change area = %v, want %v", state.Changes[0].Area, wantArea)
				}
			})
		}
	}
}

func TestHistoryOperationContinueDoesNotInvokeEditor(t *testing.T) {
	t.Setenv("GIT_EDITOR", "false")
	t.Run("cherry-pick", func(t *testing.T) {
		root := newHistoryRepository(t)
		main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
		git(t, root, "checkout", "-b", "feature")
		writeFile(t, root, "note.txt", "feature\n")
		git(t, root, "commit", "-am", "feature change")
		feature := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
		git(t, root, "checkout", main)
		writeFile(t, root, "note.txt", "main\n")
		git(t, root, "commit", "-am", "main change")
		controller, err := app.OpenProject(root)
		if err != nil {
			t.Fatal(err)
		}
		defer controller.Close()
		if err := controller.CherryPick(context.Background(), feature); err == nil {
			t.Fatal("conflicting cherry-pick unexpectedly succeeded")
		}
		writeFile(t, root, "note.txt", "resolved\n")
		if err := controller.StageChange(context.Background(), app.Change{Path: "note.txt", Area: app.Conflicts}); err != nil {
			t.Fatal(err)
		}
		if err := controller.ContinueCherryPick(context.Background()); err != nil {
			t.Fatalf("ContinueCherryPick must not invoke the user's editor: %v", err)
		}
		if state := controller.SourceControlState(); state.Operation != nil {
			t.Fatalf("continued cherry-pick retained operation: %+v", state.Operation)
		}
	})

	t.Run("rebase", func(t *testing.T) {
		root := newHistoryRepository(t)
		main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
		git(t, root, "checkout", "-b", "feature")
		writeFile(t, root, "note.txt", "feature\n")
		git(t, root, "commit", "-am", "feature change")
		git(t, root, "checkout", main)
		writeFile(t, root, "note.txt", "main\n")
		git(t, root, "commit", "-am", "main change")
		git(t, root, "checkout", "feature")
		controller, err := app.OpenProject(root)
		if err != nil {
			t.Fatal(err)
		}
		defer controller.Close()
		confirmation, err := controller.RequestRebase(main)
		if err != nil {
			t.Fatal(err)
		}
		if err := controller.ConfirmRebase(context.Background(), confirmation); err == nil {
			t.Fatal("conflicting rebase unexpectedly succeeded")
		}
		writeFile(t, root, "note.txt", "resolved\n")
		if err := controller.StageChange(context.Background(), app.Change{Path: "note.txt", Area: app.Conflicts}); err != nil {
			t.Fatal(err)
		}
		if err := controller.ContinueRebase(context.Background()); err != nil {
			t.Fatalf("ContinueRebase must not invoke the user's editor: %v", err)
		}
		if state := controller.SourceControlState(); state.Operation != nil {
			t.Fatalf("continued rebase retained operation: %+v", state.Operation)
		}
	})
}

func TestRefreshSourceControlDetectsExternallyPausedCherryPick(t *testing.T) {
	root := newHistoryRepository(t)
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature change")
	featureHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", main)
	writeFile(t, root, "note.txt", "main\n")
	git(t, root, "commit", "-am", "main change")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	waitForSourceControl(t, controller, func(state app.SourceControlState) bool { return !state.Loading })
	if output, err := runGit(root, "cherry-pick", featureHead); err == nil {
		t.Fatal("external conflicting cherry-pick unexpectedly succeeded")
	} else if !strings.Contains(output, "CONFLICT") {
		t.Fatalf("external cherry-pick output = %q", output)
	}

	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading && state.Operation != nil
	})
	if state.Operation.Kind != app.OperationCherryPick || state.Operation.Commit != featureHead || len(state.Changes) != 1 {
		t.Fatalf("externally refreshed state = operation %+v, changes %+v", state.Operation, state.Changes)
	}
}

func TestRebaseHookFailurePublishesCompleteDiagnosticsWithoutRewritingHead(t *testing.T) {
	root := newHistoryRepository(t)
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature change")
	head := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", main)
	writeFile(t, root, "main.txt", "main\n")
	git(t, root, "add", "main.txt")
	git(t, root, "commit", "-m", "main change")
	git(t, root, "checkout", "feature")
	hook := "#!/bin/sh\nprintf 'pre-rebase stdout sentinel\n'\nprintf 'pre-rebase stderr sentinel\n' >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(root, ".git", "hooks", "pre-rebase"), []byte(hook), 0o700); err != nil {
		t.Fatal(err)
	}
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	confirmation, err := controller.RequestRebase(main)
	if err != nil {
		t.Fatal(err)
	}

	if err := controller.ConfirmRebase(context.Background(), confirmation); err == nil {
		t.Fatal("pre-rebase hook failure unexpectedly succeeded")
	}
	notification := controller.Snapshot().Notification
	if notification == nil || !strings.Contains(notification.Detail, "pre-rebase stdout sentinel") || !strings.Contains(notification.Detail, "pre-rebase stderr sentinel") {
		t.Fatalf("pre-rebase diagnostics = %+v", notification)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != head {
		t.Fatalf("failed pre-rebase hook changed HEAD to %s", got)
	}
}

func newHistoryRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	return root
}
