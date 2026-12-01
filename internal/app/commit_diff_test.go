package app_test

import (
	"context"
	"strings"
	"testing"

	"bygit/internal/app"
)

func TestCommitDiffProvidesStructuredReadOnlyDiffForEveryChangedFile(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "one.txt", "one old\n")
	writeFile(t, root, "two.txt", "two old\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "one.txt", "one new\n")
	writeFile(t, root, "two.txt", "two new\n")
	git(t, root, "commit", "-am", "change two files")
	commit := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.OpenCommitDiff(context.Background(), commit); err != nil {
		t.Fatal(err)
	}
	state := controller.Snapshot()
	if state.CommitDiff == nil || len(state.CommitDiff.Files) != 2 {
		t.Fatalf("commit files = %+v, want two structured diffs", state.CommitDiff)
	}
	for i, want := range []struct {
		path, oldText, newText string
	}{{"one.txt", "one old\n", "one new\n"}, {"two.txt", "two old\n", "two new\n"}} {
		file := state.CommitDiff.Files[i]
		if file.Path != want.path || file.Diff == nil || file.Diff.OldText != want.oldText || file.Diff.CurrentText != want.newText {
			t.Errorf("file %d = %+v, diff = %+v", i, file, file.Diff)
		}
		if file.Diff.Editable || len(file.Diff.Hunks) == 0 {
			t.Errorf("file %s is editable or has no hunks: %+v", want.path, file.Diff)
		}
	}
	if !strings.Contains(state.CommitDiff.Patch, "-one old") || !strings.Contains(state.CommitDiff.Patch, "+two new") {
		t.Fatalf("combined patch lost file contents: %q", state.CommitDiff.Patch)
	}
}

func TestFileHistoryCommitDiffKeepsRenameContentAndOrigin(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "before.txt", "alpha\nbeta\ngamma\ndelta\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	first := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "mv", "before.txt", "after.txt")
	writeFile(t, root, "after.txt", "alpha\nbeta\ngamma\nrenamed\n")
	git(t, root, "commit", "-am", "rename note")
	second := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.ShowFileHistory(context.Background(), "after.txt"); err != nil {
		t.Fatal(err)
	}
	if history := controller.Snapshot().History; len(history) != 2 || history[1].Hash != first {
		t.Fatalf("rename history = %+v, want both commits", history)
	}

	if err := controller.OpenCommitDiff(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	files := controller.Snapshot().CommitDiff.Files
	if len(files) != 1 || files[0].Status != app.Renamed || files[0].OldPath != "before.txt" || files[0].Path != "after.txt" {
		t.Fatalf("rename file = %+v", files)
	}
	if files[0].Diff.OldText != "alpha\nbeta\ngamma\ndelta\n" || files[0].Diff.CurrentText != "alpha\nbeta\ngamma\nrenamed\n" {
		t.Fatalf("rename texts = old %q, new %q", files[0].Diff.OldText, files[0].Diff.CurrentText)
	}
}

func TestMergeCommitDiffUsesFirstParentAndShowsMergedChanges(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "base.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "feature.txt", "feature\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "feature")
	git(t, root, "checkout", main)
	writeFile(t, root, "main.txt", "main\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "main")
	firstParent := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "merge", "--no-ff", "feature", "-m", "merge feature")
	merge := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenCommitDiff(context.Background(), merge); err != nil {
		t.Fatal(err)
	}
	diff := controller.Snapshot().CommitDiff
	if diff == nil || diff.Base != firstParent || len(diff.Files) != 1 || diff.Files[0].Path != "feature.txt" || diff.Files[0].Diff.CurrentText != "feature\n" {
		t.Fatalf("merge commit diff = %+v", diff)
	}
}
