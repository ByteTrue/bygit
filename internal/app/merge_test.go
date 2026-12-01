package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
)

func TestMergeFastForwardsAndRefreshesOpenDocuments(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "file.txt", "main\n")
	git(t, root, "add", "file.txt")
	git(t, root, "commit", "-m", "initial")
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "file.txt", "feature\n")
	git(t, root, "add", "file.txt")
	git(t, root, "commit", "-m", "feature")
	featureHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", "main")

	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "file.txt"); err != nil {
		t.Fatalf("OpenDocument: %v", err)
	}

	if err := controller.Merge(context.Background(), "feature", app.MergeOptions{}); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != featureHead {
		t.Fatalf("HEAD = %q, want feature commit %q", got, featureHead)
	}
	state := controller.State()
	if got := state.Document.Text; got != "feature\n" {
		t.Fatalf("open document = %q, want merged contents", got)
	}
	if len(state.Changes) != 0 {
		t.Fatalf("changes after clean merge = %+v, want none", state.Changes)
	}
	if _, err := os.Stat(filepath.Join(root, "file.txt")); err != nil {
		t.Fatalf("merged file: %v", err)
	}
}

func TestMergeConflictExposesRealMergeStateAndEditableMarkers(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "file.txt", "base\n")
	git(t, root, "add", "file.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "file.txt", "theirs\n")
	git(t, root, "commit", "-am", "theirs")
	featureHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", "main")
	writeFile(t, root, "file.txt", "ours\n")
	git(t, root, "commit", "-am", "ours")
	writeFile(t, root, "unrelated.txt", "keep me\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "file.txt"); err != nil {
		t.Fatal(err)
	}

	err = controller.Merge(context.Background(), "feature", app.MergeOptions{})
	if err == nil {
		t.Fatal("Merge succeeded despite a text conflict")
	}
	state := controller.SourceControlState()
	if !strings.Contains(state.Document.Text, "<<<<<<<") || state.Document.Dirty {
		t.Fatalf("conflict did not refresh clean open document: %+v", state.Document)
	}
	if !state.Merge.InProgress || state.Merge.Head != featureHead {
		t.Fatalf("merge state = %+v, want MERGE_HEAD %q", state.Merge, featureHead)
	}
	controller.RefreshSourceControl()
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading
	})
	if state.Notification == nil || state.Notification.Summary != "Could not merge feature" {
		t.Fatalf("background refresh erased merge diagnostic: %+v", state.Notification)
	}
	var conflict *app.Change
	for i := range state.Changes {
		if state.Changes[i].Path == "file.txt" && state.Changes[i].Area == app.Conflicts {
			conflict = &state.Changes[i]
		}
	}
	if conflict == nil {
		t.Fatalf("conflicted changes = %+v", state.Changes)
	}
	controller.SelectChange(*conflict)
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && !s.DiffLoading
	})
	if state.Diff.Area != app.Conflicts || !state.Diff.Editable {
		t.Fatalf("conflict diff = %+v", state.Diff)
	}
	if state.Diff.OldText != "ours\n" || state.Diff.TheirsText != "theirs\n" {
		t.Fatalf("conflict versions = ours %q, theirs %q", state.Diff.OldText, state.Diff.TheirsText)
	}
	for _, marker := range []string{"<<<<<<<", "ours\n", "=======", "theirs\n", ">>>>>>>"} {
		if !strings.Contains(state.Diff.CurrentText, marker) {
			t.Fatalf("conflict working text %q lacks %q", state.Diff.CurrentText, marker)
		}
	}
	if got := string(mustReadFile(t, filepath.Join(root, "unrelated.txt"))); got != "keep me\n" {
		t.Fatalf("conflict merge changed unrelated work: %q", got)
	}
}

func TestContinueMergeCommitsSavedResolutionAndKeepsUnrelatedWork(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "file.txt", "base\n")
	git(t, root, "add", "file.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "file.txt", "theirs\n")
	git(t, root, "commit", "-am", "theirs")
	git(t, root, "checkout", "main")
	writeFile(t, root, "file.txt", "ours\n")
	git(t, root, "commit", "-am", "ours")
	writeFile(t, root, "unrelated.txt", "keep me\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.Merge(context.Background(), "feature", app.MergeOptions{}); err == nil {
		t.Fatal("Merge succeeded despite a text conflict")
	}
	state := controller.SourceControlState()
	var conflict app.Change
	for _, change := range state.Changes {
		if change.Path == "file.txt" && change.Area == app.Conflicts {
			conflict = change
		}
	}
	controller.SelectChange(conflict)
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && s.Diff.Area == app.Conflicts && !s.DiffLoading
	})
	if err := controller.EditDiff("resolved\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.SaveDiff(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := controller.StageChange(context.Background(), conflict); err != nil {
		t.Fatal(err)
	}

	t.Setenv("GIT_EDITOR", "false")
	if err := continueMerge(controller); err != nil {
		t.Fatalf("ContinueMerge must not invoke the user's editor: %v", err)
	}
	if got := git(t, root, "show", "HEAD:file.txt"); got != "resolved\n" {
		t.Fatalf("merged blob = %q", got)
	}
	if got := strings.Fields(git(t, root, "show", "-s", "--format=%P", "HEAD")); len(got) != 2 {
		t.Fatalf("merge parents = %v, want two", got)
	}
	state = controller.SourceControlState()
	if state.Merge.InProgress || state.Merge.Head != "" {
		t.Fatalf("completed merge retained state: %+v", state.Merge)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "unrelated.txt"))); got != "keep me\n" {
		t.Fatalf("continue changed unrelated work: %q", got)
	}
}

func TestAbortMergeRestoresPreMergeHeadAndPreservesOtherWork(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "file.txt", "base\n")
	writeFile(t, root, "other.txt", "other base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "file.txt", "theirs\n")
	git(t, root, "commit", "-am", "theirs")
	git(t, root, "checkout", "main")
	writeFile(t, root, "file.txt", "ours\n")
	git(t, root, "commit", "-am", "ours")
	oursHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	writeFile(t, root, "other.txt", "precious unstaged work\n")
	writeFile(t, root, "untracked.txt", "also keep me\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "file.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.Merge(context.Background(), "feature", app.MergeOptions{}); err == nil {
		t.Fatal("Merge succeeded despite a text conflict")
	}

	if err := controller.AbortMerge(context.Background()); err != nil {
		t.Fatalf("AbortMerge: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != oursHead {
		t.Fatalf("HEAD after abort = %q, want %q", got, oursHead)
	}
	if got := git(t, root, "show", "HEAD:file.txt"); got != "ours\n" {
		t.Fatalf("HEAD blob after abort = %q", got)
	}
	state := controller.SourceControlState()
	if state.Merge.InProgress || state.Document.Text != "ours\n" || state.Document.Dirty {
		t.Fatalf("state after abort = merge %+v, document %+v", state.Merge, state.Document)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "other.txt"))); got != "precious unstaged work\n" {
		t.Fatalf("abort discarded other work: %q", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "untracked.txt"))); got != "also keep me\n" {
		t.Fatalf("abort discarded untracked work: %q", got)
	}
}

func TestMergeNoFastForwardCreatesMergeCommit(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "file.txt", "base\n")
	git(t, root, "add", "file.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "file.txt", "feature\n")
	git(t, root, "commit", "-am", "feature")
	git(t, root, "checkout", "main")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.Merge(context.Background(), "feature", app.MergeOptions{NoFastForward: true}); err != nil {
		t.Fatalf("Merge --no-ff: %v", err)
	}
	if parents := strings.Fields(git(t, root, "show", "-s", "--format=%P", "HEAD")); len(parents) != 2 {
		t.Fatalf("merge parents = %v, want two", parents)
	}
	if got := git(t, root, "show", "HEAD:file.txt"); got != "feature\n" {
		t.Fatalf("merged blob = %q", got)
	}
}

func TestMergeFastForwardOnlyRejectsDivergenceWithoutChangingHead(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "file.txt", "base\n")
	git(t, root, "add", "file.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "feature.txt", "feature\n")
	git(t, root, "add", "feature.txt")
	git(t, root, "commit", "-m", "feature")
	git(t, root, "checkout", "main")
	writeFile(t, root, "main.txt", "main\n")
	git(t, root, "add", "main.txt")
	git(t, root, "commit", "-m", "main")
	mainHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	err = controller.Merge(context.Background(), "feature", app.MergeOptions{FastForwardOnly: true})
	if err == nil {
		t.Fatal("Merge --ff-only succeeded with divergent branches")
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != mainHead {
		t.Fatalf("rejected merge changed HEAD to %q", got)
	}
	if state := controller.SourceControlState(); state.Merge.InProgress {
		t.Fatalf("rejected fast-forward left merge state: %+v", state.Merge)
	}
}

func TestSquashMergeStagesResultForOrdinaryCommitWithoutMergeState(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "file.txt", "base\n")
	git(t, root, "add", "file.txt")
	git(t, root, "commit", "-m", "base")
	baseHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "file.txt", "squashed\n")
	git(t, root, "commit", "-am", "feature")
	git(t, root, "checkout", "main")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.Merge(context.Background(), "feature", app.MergeOptions{Squash: true}); err != nil {
		t.Fatalf("Merge --squash: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != baseHead {
		t.Fatalf("squash created a commit: HEAD %q, want %q", got, baseHead)
	}
	if got := git(t, root, "show", ":file.txt"); got != "squashed\n" {
		t.Fatalf("squashed index blob = %q", got)
	}
	state := controller.SourceControlState()
	if state.Merge.InProgress {
		t.Fatalf("squash incorrectly exposed MERGE_HEAD: %+v", state.Merge)
	}
	if len(state.Changes) != 1 || state.Changes[0].Area != app.Staged || state.Changes[0].Path != "file.txt" {
		t.Fatalf("squashed changes = %+v", state.Changes)
	}
	if err := controller.Commit(context.Background(), app.CommitOptions{Message: "squashed feature"}); err != nil {
		t.Fatalf("Commit squash result: %v", err)
	}
	if parents := strings.Fields(git(t, root, "show", "-s", "--format=%P", "HEAD")); len(parents) != 1 || parents[0] != baseHead {
		t.Fatalf("squash commit parents = %v, want only %q", parents, baseHead)
	}
}

func TestMergeRejectsUnsavedEditorsBeforeRunningGit(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "file.txt", "base\n")
	writeFile(t, root, "other.txt", "other\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "file.txt", "feature\n")
	git(t, root, "commit", "-am", "feature")
	git(t, root, "checkout", "main")
	mainHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenDocument(context.Background(), "file.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("precious unsaved draft"); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "other.txt"); err != nil {
		t.Fatal(err)
	}

	err = controller.Merge(context.Background(), "feature", app.MergeOptions{})
	if err == nil || !strings.Contains(err.Error(), "unsaved") {
		t.Fatalf("Merge with inactive unsaved editor error = %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != mainHead {
		t.Fatalf("rejected merge changed HEAD to %q", got)
	}
	if err := controller.SelectDocument("file.txt"); err != nil {
		t.Fatal(err)
	}
	if got := controller.Snapshot().Document; got.Text != "precious unsaved draft" || !got.Dirty {
		t.Fatalf("rejected merge lost draft: %+v", got)
	}
}

func TestContinueAndAbortMergeRejectUnsavedEditors(t *testing.T) {
	for _, operation := range []string{"continue", "abort"} {
		t.Run(operation, func(t *testing.T) {
			root := t.TempDir()
			git(t, root, "init")
			git(t, root, "config", "user.name", "bygit tests")
			git(t, root, "config", "user.email", "tests@example.invalid")
			writeFile(t, root, "file.txt", "base\n")
			writeFile(t, root, "other.txt", "other\n")
			git(t, root, "add", ".")
			git(t, root, "commit", "-m", "base")
			git(t, root, "checkout", "-b", "feature")
			writeFile(t, root, "file.txt", "theirs\n")
			git(t, root, "commit", "-am", "theirs")
			git(t, root, "checkout", "main")
			writeFile(t, root, "file.txt", "ours\n")
			git(t, root, "commit", "-am", "ours")
			controller, err := app.OpenProject(root)
			if err != nil {
				t.Fatal(err)
			}
			defer controller.Close()
			if err := controller.Merge(context.Background(), "feature", app.MergeOptions{}); err == nil {
				t.Fatal("Merge succeeded despite a text conflict")
			}
			if operation == "continue" {
				writeFile(t, root, "file.txt", "resolved\n")
				git(t, root, "add", "file.txt")
			}
			if err := controller.OpenDocument(context.Background(), "other.txt"); err != nil {
				t.Fatal(err)
			}
			if err := controller.EditDocument("precious unsaved draft"); err != nil {
				t.Fatal(err)
			}

			if operation == "continue" {
				err = continueMerge(controller)
			} else {
				err = controller.AbortMerge(context.Background())
			}
			if err == nil || !strings.Contains(err.Error(), "unsaved") {
				t.Fatalf("%s with unsaved editor error = %v", operation, err)
			}
			if state := controller.SourceControlState(); !state.Merge.InProgress || state.Document.Text != "precious unsaved draft" || !state.Document.Dirty {
				t.Fatalf("rejected %s changed state: merge %+v, document %+v", operation, state.Merge, state.Document)
			}
		})
	}
}

func TestMergePublishesHookDiagnosticsAndNoVerifySkipsHooks(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "file.txt", "base\n")
	git(t, root, "add", "file.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "feature.txt", "feature\n")
	git(t, root, "add", "feature.txt")
	git(t, root, "commit", "-m", "feature")
	git(t, root, "checkout", "main")
	writeFile(t, root, "main.txt", "main\n")
	git(t, root, "add", "main.txt")
	git(t, root, "commit", "-m", "main")
	mainHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	hook := "#!/bin/sh\nprintf 'merge hook stdout sentinel\\n'\nprintf 'merge hook stderr sentinel\\n' >&2\nexit 23\n"
	if err := os.WriteFile(filepath.Join(root, ".git", "hooks", "pre-merge-commit"), []byte(hook), 0o700); err != nil {
		t.Fatal(err)
	}
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	err = controller.Merge(context.Background(), "feature", app.MergeOptions{})
	if err == nil {
		t.Fatal("Merge succeeded despite failing pre-merge-commit hook")
	}
	for _, want := range []string{"merge hook stdout sentinel", "merge hook stderr sentinel", "git --no-optional-locks merge"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("merge diagnostic %q lacks %q", err, want)
		}
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != mainHead {
		t.Fatalf("failed hook changed HEAD to %q", got)
	}
	if state := controller.SourceControlState(); !state.Merge.InProgress {
		t.Fatalf("failed hook did not retain real merge state: %+v", state.Merge)
	}
	if err := controller.AbortMerge(context.Background()); err != nil {
		t.Fatalf("AbortMerge after failed hook: %v", err)
	}

	if err := controller.Merge(context.Background(), "feature", app.MergeOptions{NoVerify: true}); err != nil {
		t.Fatalf("Merge --no-verify: %v", err)
	}
	if parents := strings.Fields(git(t, root, "show", "-s", "--format=%P", "HEAD")); len(parents) != 2 {
		t.Fatalf("no-verify merge parents = %v, want two", parents)
	}
}

func TestMergeLeavesSavedDirtyAndIndexedWorkUntouchedWhenGitRejectsIt(t *testing.T) {
	for _, area := range []string{"working tree", "index"} {
		t.Run(area, func(t *testing.T) {
			root := t.TempDir()
			git(t, root, "init")
			git(t, root, "config", "user.name", "bygit tests")
			git(t, root, "config", "user.email", "tests@example.invalid")
			writeFile(t, root, "file.txt", "base\n")
			git(t, root, "add", "file.txt")
			git(t, root, "commit", "-m", "base")
			git(t, root, "checkout", "-b", "feature")
			writeFile(t, root, "file.txt", "feature\n")
			git(t, root, "commit", "-am", "feature")
			git(t, root, "checkout", "main")
			mainHead := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
			writeFile(t, root, "file.txt", "precious local work\n")
			if area == "index" {
				git(t, root, "add", "file.txt")
			}
			controller, err := app.OpenProject(root)
			if err != nil {
				t.Fatal(err)
			}
			defer controller.Close()

			err = controller.Merge(context.Background(), "feature", app.MergeOptions{})
			if err == nil {
				t.Fatal("Merge overwrote saved local work")
			}
			if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != mainHead {
				t.Fatalf("rejected merge changed HEAD to %q", got)
			}
			if got := string(mustReadFile(t, filepath.Join(root, "file.txt"))); got != "precious local work\n" {
				t.Fatalf("rejected merge changed working file to %q", got)
			}
			wantIndex := "base\n"
			if area == "index" {
				wantIndex = "precious local work\n"
			}
			if got := git(t, root, "show", ":file.txt"); got != wantIndex {
				t.Fatalf("rejected merge changed index to %q, want %q", got, wantIndex)
			}
		})
	}
}

func TestMergeModifyDeleteConflictsExposeAvailableTextVersions(t *testing.T) {
	for _, deletedSide := range []string{"ours", "theirs"} {
		t.Run(deletedSide, func(t *testing.T) {
			root := t.TempDir()
			git(t, root, "init")
			git(t, root, "config", "user.name", "bygit tests")
			git(t, root, "config", "user.email", "tests@example.invalid")
			writeFile(t, root, "file.txt", "base\n")
			git(t, root, "add", "file.txt")
			git(t, root, "commit", "-m", "base")
			git(t, root, "checkout", "-b", "feature")
			if deletedSide == "theirs" {
				git(t, root, "rm", "file.txt")
				git(t, root, "commit", "-m", "delete on feature")
			} else {
				writeFile(t, root, "file.txt", "theirs\n")
				git(t, root, "commit", "-am", "modify on feature")
			}
			git(t, root, "checkout", "main")
			if deletedSide == "ours" {
				git(t, root, "rm", "file.txt")
				git(t, root, "commit", "-m", "delete on main")
			} else {
				writeFile(t, root, "file.txt", "ours\n")
				git(t, root, "commit", "-am", "modify on main")
			}
			controller, err := app.OpenProject(root)
			if err != nil {
				t.Fatal(err)
			}
			defer controller.Close()
			if err := controller.Merge(context.Background(), "feature", app.MergeOptions{}); err == nil {
				t.Fatal("Merge unexpectedly resolved modify/delete conflict")
			}
			controller.SelectChange(app.Change{Path: "file.txt", Area: app.Conflicts, Status: app.Conflict})
			state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
				return s.Diff != nil && !s.DiffLoading
			})
			diff := state.Diff
			if diff == nil {
				t.Fatal("modify/delete conflict has no diff")
			}
			wantOld, wantTheirs := "ours\n", ""
			if deletedSide == "ours" {
				wantOld, wantTheirs = "", "theirs\n"
			}
			if diff.OldText != wantOld || diff.TheirsText != wantTheirs {
				t.Fatalf("conflict versions = old %q, theirs %q; want %q, %q", diff.OldText, diff.TheirsText, wantOld, wantTheirs)
			}
		})
	}
}

func continueMerge(controller *app.Controller) error {
	confirmation, err := controller.RequestContinueMerge()
	if err != nil {
		return err
	}
	return controller.ContinueMerge(context.Background(), confirmation)
}
