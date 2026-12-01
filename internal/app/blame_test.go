package app_test

import (
	"context"
	"strings"
	"testing"

	"bygit/internal/app"
)

func TestBlameAttributesCommittedAndWorkingLinesAndJumpsToCommitDiff(t *testing.T) {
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
	if err := controller.ShowFileHistory(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.ShowBlame(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	blame := controller.Snapshot().Blame
	if blame == nil || blame.Path != "note.txt" || len(blame.Lines) != 3 {
		t.Fatalf("blame = %+v", blame)
	}
	if line := blame.Lines[0]; line.Commit != base || line.Author != "Alice" || line.Summary != "base" || line.Text != "first" || line.Line != 1 || line.NotCommitted {
		t.Errorf("base blame line = %+v", line)
	}
	if line := blame.Lines[1]; line.Commit != changed || line.Author != "Bob" || line.Summary != "change second" || line.Text != "changed" || line.Line != 2 || line.NotCommitted {
		t.Errorf("changed blame line = %+v", line)
	}
	if line := blame.Lines[2]; !line.NotCommitted || line.Text != "working" || line.Line != 3 {
		t.Errorf("working blame line = %+v", line)
	}
	if err := controller.OpenBlameLine(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	state := controller.Snapshot()
	if state.CommitDiff == nil || state.CommitDiff.Commit != changed || len(state.History) != 2 || state.Blame != nil {
		t.Fatalf("blame navigation state = %+v", state)
	}
}

func TestBlameNavigationIgnoresUnrelatedFileHistory(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "old\n")
	writeFile(t, root, "other.txt", "other\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "new\n")
	git(t, root, "commit", "-am", "change note")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.ShowFileHistory(context.Background(), "other.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.ShowBlame(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenBlameLine(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	diff := controller.Snapshot().CommitDiff
	if diff == nil || diff.Path != "note.txt" || len(diff.Files) != 1 || diff.Files[0].Path != "note.txt" {
		t.Fatalf("blame navigation inherited unrelated history filter: %+v", diff)
	}
}

func TestWorkingTreeBlameNavigationOpensTheLineBaseCommit(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "first\nsecond\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	base := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	writeFile(t, root, "note.txt", "first\nchanged\n")
	git(t, root, "commit", "-am", "change second")
	changed := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	writeFile(t, root, "note.txt", "first\nchanged\nworking\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.ShowBlame(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	line := controller.Snapshot().Blame.Lines[2]
	if !line.NotCommitted || line.PreviousCommit != changed {
		t.Fatalf("working line = %+v, want base commit %s", line, changed)
	}
	if err := controller.OpenBlameLine(context.Background(), 2); err != nil {
		t.Fatalf("working-tree blame navigation failed: %v", err)
	}
	diff := controller.Snapshot().CommitDiff
	if diff == nil || diff.Commit != changed || diff.Base != base || diff.Path != "note.txt" || len(diff.Files) != 1 {
		t.Fatalf("working-tree blame diff = %+v", diff)
	}
	if !strings.Contains(diff.Patch, "+changed") || strings.Contains(diff.Patch, "+working") {
		t.Fatalf("working-tree blame diff shows the wrong revision: %q", diff.Patch)
	}
}
