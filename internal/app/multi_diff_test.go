package app_test

import (
	"context"
	"testing"

	"bygit/internal/app"
)

func TestMultiDiffReviewsRealChangesAndOpensEditableSingleDiff(t *testing.T) {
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
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.ShowMultiDiff(context.Background()); err != nil {
		t.Fatal(err)
	}
	state := controller.Snapshot()
	if state.MultiDiff == nil || len(state.MultiDiff.Files) != 2 {
		t.Fatalf("multi-diff = %+v, want two files", state.MultiDiff)
	}
	for i, want := range []struct{ path, oldText, newText string }{
		{"one.txt", "one old\n", "one new\n"}, {"two.txt", "two old\n", "two new\n"},
	} {
		file := state.MultiDiff.Files[i]
		if file.Change.Path != want.path || file.Diff.OldText != want.oldText || file.Diff.CurrentText != want.newText {
			t.Errorf("multi-diff file %d = change %+v, diff %+v", i, file.Change, file.Diff)
		}
	}

	controller.SelectChange(state.MultiDiff.Files[0].Change)
	state = waitForSourceControl(t, controller, func(state app.State) bool {
		return state.MultiDiff == nil && state.Diff != nil && !state.DiffLoading
	})
	if !state.Diff.Editable || state.Diff.Path != "one.txt" {
		t.Fatalf("single diff = %+v", state.Diff)
	}
	if err := controller.EditDiff("one corrected\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.SaveDiff(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := string(mustReadFile(t, root+"/one.txt")); got != "one corrected\n" {
		t.Fatalf("saved multi-diff selection = %q", got)
	}
}
