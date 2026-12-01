package app_test

import (
	"context"
	"strings"
	"testing"

	"bygit/internal/app"
)

// newCompareRepo builds a repository with a base commit, a main-line change, a
// feature branch from the base, a tag at the base, and a remote-tracking ref at
// the main tip. It returns the root, base, main, and feature commit hashes.
func newCompareRepo(t *testing.T) (root, base, main, feature string) {
	t.Helper()
	root = t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "Alice")
	git(t, root, "config", "user.email", "alice@example.invalid")
	writeFile(t, root, "shared.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	base = strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "tag", "base-tag", base)
	writeFile(t, root, "shared.txt", "main\n")
	git(t, root, "commit", "-am", "main change")
	main = strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "update-ref", "refs/remotes/origin/main", main)
	git(t, root, "checkout", "-b", "feature", base)
	writeFile(t, root, "feature.txt", "feature\n")
	git(t, root, "add", "feature.txt")
	git(t, root, "commit", "-m", "feature change")
	feature = strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	return root, base, main, feature
}

func TestCompareCommitWithBranchTagAndRemoteRef(t *testing.T) {
	root, base, mainCommit, feature := newCompareRepo(t)
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.CompareHistoryCommitWithRef(context.Background(), feature, "main"); err != nil {
		t.Fatal(err)
	}
	state := controller.Snapshot()
	diff := state.CommitDiff
	if diff == nil {
		t.Fatal("compare with main opened no diff")
	}
	if diff.Commit != feature || diff.Base != mainCommit || diff.BaseLabel != "main" || diff.MergeBase {
		t.Fatalf("compare with main = commit %s base %s label %q mergeBase %v", diff.Commit, diff.Base, diff.BaseLabel, diff.MergeBase)
	}
	paths := make(map[string]bool)
	for _, file := range diff.Files {
		paths[file.Path] = true
		if file.Diff == nil || file.Diff.Editable {
			t.Errorf("comparison file %+v is not read-only", file)
			continue
		}
		if file.Diff.Path != file.Path {
			t.Errorf("comparison diff path = %q, file = %q", file.Diff.Path, file.Path)
		}
	}
	if !paths["feature.txt"] || !paths["shared.txt"] {
		t.Fatalf("compare with main paths = %v, want feature.txt and shared.txt", paths)
	}
	if !strings.Contains(diff.Patch, "+feature") || !strings.Contains(diff.Patch, "+base") {
		t.Fatalf("comparison patch lost content: %q", diff.Patch)
	}
	for _, file := range diff.Files {
		if file.Path != "feature.txt" {
			continue
		}
		if file.Status != app.Added || file.Diff.OldText != "" || file.Diff.CurrentText != "feature\n" || len(file.Diff.Hunks) == 0 {
			t.Fatalf("feature.txt comparison = status %v old %q new %q hunks %d", file.Status, file.Diff.OldText, file.Diff.CurrentText, len(file.Diff.Hunks))
		}
	}

	if err := controller.CompareHistoryCommitWithRef(context.Background(), feature, "base-tag"); err != nil {
		t.Fatal(err)
	}
	diff = controller.Snapshot().CommitDiff
	if diff == nil || diff.Base != base || diff.BaseLabel != "base-tag" {
		t.Fatalf("compare with tag = %+v, want base %s", diff, base)
	}
	if len(diff.Files) != 1 || diff.Files[0].Path != "feature.txt" {
		t.Fatalf("compare with tag files = %+v, want only feature.txt", diff.Files)
	}

	if err := controller.CompareHistoryCommitWithRef(context.Background(), feature, "origin/main"); err != nil {
		t.Fatal(err)
	}
	diff = controller.Snapshot().CommitDiff
	if diff == nil || diff.Base != mainCommit || diff.BaseLabel != "origin/main" {
		t.Fatalf("compare with remote ref = %+v, want base %s", diff, mainCommit)
	}

	if err := controller.CompareHistoryCommitWithRef(context.Background(), mainCommit, feature); err != nil {
		t.Fatal(err)
	}
	diff = controller.Snapshot().CommitDiff
	if diff == nil || diff.Base != feature || diff.BaseLabel != feature {
		t.Fatalf("compare with arbitrary commit = %+v, want base %s", diff, feature)
	}

	if err := controller.ShowFileHistory(context.Background(), "shared.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CompareHistoryCommitWithRef(context.Background(), feature, "main"); err != nil {
		t.Fatal(err)
	}
	diff = controller.Snapshot().CommitDiff
	if diff == nil || len(diff.Files) != 1 || diff.Files[0].Path != "shared.txt" {
		t.Fatalf("file history comparison = %+v, want only shared.txt", diff)
	}
}

func TestCompareCommitWithMergeBase(t *testing.T) {
	root, base, _, feature := newCompareRepo(t)
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.CompareHistoryCommitWithMergeBase(context.Background(), feature, "main"); err != nil {
		t.Fatal(err)
	}
	diff := controller.Snapshot().CommitDiff
	if diff == nil || diff.Commit != feature || diff.Base != base || diff.BaseLabel != "main" || !diff.MergeBase {
		t.Fatalf("merge-base comparison = %+v, want base %s", diff, base)
	}
	if len(diff.Files) != 1 || diff.Files[0].Path != "feature.txt" || diff.Files[0].Status != app.Added {
		t.Fatalf("merge-base files = %+v, want only the added feature.txt", diff.Files)
	}
}

func TestCompareCommitFailuresPublishDiagnostics(t *testing.T) {
	root, _, mainCommit, feature := newCompareRepo(t)
	git(t, root, "checkout", "--orphan", "lonely")
	git(t, root, "rm", "-rf", "--cached", ".")
	writeFile(t, root, "lonely.txt", "lonely\n")
	git(t, root, "add", "lonely.txt")
	git(t, root, "commit", "-m", "orphan")
	lonely := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	err = controller.CompareHistoryCommitWithRef(context.Background(), mainCommit, "missing-ref")
	if err == nil || !strings.Contains(err.Error(), "missing-ref") {
		t.Fatalf("compare with a missing ref error = %v", err)
	}
	state := controller.Snapshot()
	if state.Notification == nil || state.Notification.Summary != "Could not compare commits" || !strings.Contains(state.Notification.Detail, "missing-ref") {
		t.Fatalf("missing-ref notification = %+v", state.Notification)
	}
	if state.CommitDiff != nil {
		t.Fatalf("failed comparison left a diff: %+v", state.CommitDiff)
	}
	if err := controller.CompareHistoryCommitWithRef(context.Background(), feature, "  "); err == nil || !strings.Contains(err.Error(), "reference is empty") {
		t.Fatalf("empty reference error = %v", err)
	}
	if err := controller.CompareHistoryCommitWithRef(context.Background(), "  ", "main"); err == nil || !strings.Contains(err.Error(), "commit is empty") {
		t.Fatalf("empty commit error = %v", err)
	}

	err = controller.CompareHistoryCommitWithMergeBase(context.Background(), lonely, "main")
	if err == nil {
		t.Fatal("merge base without a common ancestor succeeded")
	}
	state = controller.Snapshot()
	if state.Notification == nil || state.Notification.Summary != "Could not compare commits" || !strings.Contains(state.Notification.Detail, "merge base") {
		t.Fatalf("merge-base notification = %+v", state.Notification)
	}
}

func TestInlineBlameAttributesDocumentLinesAndHides(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "Alice")
	git(t, root, "config", "user.email", "alice@example.invalid")
	writeFile(t, root, "note.txt", "first\nsecond\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	base := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "config", "user.name", "Bob")
	git(t, root, "config", "user.email", "bob@example.invalid")
	writeFile(t, root, "note.txt", "first\nchanged\n")
	git(t, root, "commit", "-am", "change second")
	changed := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	writeFile(t, root, "note.txt", "first\nchanged\nworking\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.ShowInlineBlame(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	state := controller.Snapshot()
	inline := state.InlineBlame
	if inline == nil || inline.Path != "note.txt" || len(inline.Lines) != 3 {
		t.Fatalf("inline blame = %+v", inline)
	}
	if state.Blame != nil {
		t.Fatalf("inline blame replaced the separate blame view: %+v", state.Blame)
	}
	if line := inline.Lines[0]; line.Commit != base || line.Author != "Alice" || line.Summary != "base" || line.Text != "first" || line.NotCommitted {
		t.Errorf("first inline blame line = %+v", line)
	}
	if line := inline.Lines[1]; line.Commit != changed || line.Author != "Bob" || line.Summary != "change second" || line.Text != "changed" || line.NotCommitted {
		t.Errorf("second inline blame line = %+v", line)
	}
	if line := inline.Lines[2]; !line.NotCommitted || line.Text != "working" {
		t.Errorf("working inline blame line = %+v", line)
	}

	controller.HideInlineBlame()
	if inline := controller.Snapshot().InlineBlame; inline != nil {
		t.Fatalf("inline blame was not hidden: %+v", inline)
	}
}

func TestShowCommitInHistorySelectsBlamedCommit(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "Alice")
	git(t, root, "config", "user.email", "alice@example.invalid")
	writeFile(t, root, "note.txt", "first\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	base := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	writeFile(t, root, "note.txt", "second\n")
	git(t, root, "commit", "-am", "second")
	second := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.ShowCommitInHistory(context.Background(), base); err != nil {
		t.Fatal(err)
	}
	state := controller.Snapshot()
	if len(state.History) != 2 || state.HistorySelection != base {
		t.Fatalf("history selection = %q of %+v", state.HistorySelection, state.History)
	}
	if state.Notification != nil {
		t.Fatalf("successful history jump left a notification: %+v", state.Notification)
	}

	if err := controller.ShowCommitInHistory(context.Background(), strings.Repeat("f", 40)); err == nil {
		t.Fatal("history jump to an unknown commit succeeded")
	}
	state = controller.Snapshot()
	if state.Notification == nil || state.Notification.Summary != "Could not show commit in history" {
		t.Fatalf("failed history jump notification = %+v", state.Notification)
	}
	if err := controller.ShowCommitInHistory(context.Background(), second); err != nil || controller.Snapshot().HistorySelection != second {
		t.Fatalf("second history jump = %v, selection %q", err, controller.Snapshot().HistorySelection)
	}
}
