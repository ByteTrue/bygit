package app_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
)

func newHunkRepo(t *testing.T, path, contents string) (string, *app.Controller) {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, path, contents)
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = controller.Close() })
	controller.RefreshSourceControl()
	return root, controller
}

func selectedWorkingDiff(t *testing.T, controller *app.Controller, hunks int) app.SourceControlState {
	t.Helper()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.WorkingTree
	})
	controller.SelectChange(state.Changes[0])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.Area == app.WorkingTree && len(s.Diff.Hunks) == hunks
	})
	return state
}

func numberedLines(total int) string {
	var builder strings.Builder
	for i := 1; i <= total; i++ {
		builder.WriteString(itoa(i))
		builder.WriteString("\n")
	}
	return builder.String()
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	var digits []byte
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	return string(digits)
}

func replaceLine(t *testing.T, root, path string, line int, text string) {
	t.Helper()
	contents := strings.Split(strings.TrimSuffix(string(mustReadFile(t, filepath.Join(root, path))), "\n"), "\n")
	contents[line-1] = text
	writeFile(t, root, path, strings.Join(contents, "\n")+"\n")
}

func TestStageHunkStagesOnlyThatHunk(t *testing.T) {
	root, controller := newHunkRepo(t, "note.txt", numberedLines(20))
	replaceLine(t, root, "note.txt", 1, "one changed")
	replaceLine(t, root, "note.txt", 20, "twenty changed")
	controller.RefreshSourceControl()
	state := selectedWorkingDiff(t, controller, 2)
	change := state.Changes[0]

	if err := controller.StageDiffSelection(context.Background(), change, app.DiffSelection{Hunk: 1}); err != nil {
		t.Fatal(err)
	}

	index := git(t, root, "show", ":note.txt")
	if !strings.Contains(index, "twenty changed\n") || strings.Contains(index, "one changed\n") {
		t.Fatalf("index after staging hunk 1 = %q", index)
	}
	working := string(mustReadFile(t, filepath.Join(root, "note.txt")))
	if !strings.Contains(working, "one changed\n") || !strings.Contains(working, "twenty changed\n") {
		t.Fatalf("staging a hunk changed the working tree: %q", working)
	}
	stagedDiff := git(t, root, "diff", "--cached", "--", "note.txt")
	if !strings.Contains(stagedDiff, "+twenty changed") || strings.Contains(stagedDiff, "+one changed") {
		t.Fatalf("staged diff after staging hunk 1 = %q", stagedDiff)
	}
	workingDiff := git(t, root, "diff", "--", "note.txt")
	if !strings.Contains(workingDiff, "+one changed") || strings.Contains(workingDiff, "+twenty changed") {
		t.Fatalf("working diff after staging hunk 1 = %q", workingDiff)
	}

	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && !s.DiffLoading && s.Diff != nil && s.Selected != nil && s.Selected.Area == app.WorkingTree && len(s.Diff.Hunks) == 1
	})
	if len(state.Diff.Hunks) != 1 || state.Diff.Hunks[0].OldStart != 1 {
		t.Fatalf("working diff after staging hunk 1 = %#v", state.Diff)
	}
	areas := map[app.ChangeArea]bool{}
	for _, item := range state.Changes {
		areas[item.Area] = true
	}
	if !areas[app.Staged] || !areas[app.WorkingTree] {
		t.Fatalf("Source Control groups after staging hunk 1 = %#v", state.Changes)
	}
}

func TestStageSelectedLinesStagesOnlyThoseAddedLines(t *testing.T) {
	root, controller := newHunkRepo(t, "note.txt", numberedLines(10))
	writeFile(t, root, "note.txt", "1\n2\n3\n4\n5\nfive a\nfive b\n6\n7\n8\n9\n10\n")
	controller.RefreshSourceControl()
	state := selectedWorkingDiff(t, controller, 1)
	change := state.Changes[0]
	selection := app.DiffSelection{Hunk: 0, Lines: &app.LineSelection{Side: app.NewLines, Start: 6, End: 6}}

	if err := controller.StageDiffSelection(context.Background(), change, selection); err != nil {
		t.Fatal(err)
	}

	index := git(t, root, "show", ":note.txt")
	if !strings.Contains(index, "five a\n") || strings.Contains(index, "five b\n") {
		t.Fatalf("index after staging one added line = %q", index)
	}
	working := string(mustReadFile(t, filepath.Join(root, "note.txt")))
	if !strings.Contains(working, "five a\n") || !strings.Contains(working, "five b\n") {
		t.Fatalf("staging a line changed the working tree: %q", working)
	}
	stagedDiff := git(t, root, "diff", "--cached", "--", "note.txt")
	if !strings.Contains(stagedDiff, "+five a") || strings.Contains(stagedDiff, "+five b") {
		t.Fatalf("staged diff after staging one added line = %q", stagedDiff)
	}
	workingDiff := git(t, root, "diff", "--", "note.txt")
	if !strings.Contains(workingDiff, "+five b") || strings.Contains(workingDiff, "+five a") {
		t.Fatalf("working diff after staging one added line = %q", workingDiff)
	}
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && !s.DiffLoading && s.Diff != nil && s.Selected != nil && s.Selected.Area == app.WorkingTree && len(s.Diff.Hunks) == 1
	})
}

func TestStageSelectedLinesRejectsSplittingAReplacementBlock(t *testing.T) {
	root, controller := newHunkRepo(t, "note.txt", numberedLines(5))
	writeFile(t, root, "note.txt", "1\n2\nfive a\nfive b\nfive c\n4\n5\n")
	controller.RefreshSourceControl()
	state := selectedWorkingDiff(t, controller, 1)
	before := git(t, root, "show", ":note.txt")
	selection := app.DiffSelection{Hunk: 0, Lines: &app.LineSelection{Side: app.NewLines, Start: 3, End: 4}}

	err := controller.StageDiffSelection(context.Background(), state.Changes[0], selection)
	if err == nil || !strings.Contains(err.Error(), "splits a modified block") {
		t.Fatalf("staging half a replacement block error = %v", err)
	}
	if after := git(t, root, "show", ":note.txt"); after != before {
		t.Fatalf("rejected selection changed the index: before %q after %q", before, after)
	}
}

func selectedStagedDiff(t *testing.T, controller *app.Controller, hunks int) app.SourceControlState {
	t.Helper()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.Staged
	})
	controller.SelectChange(state.Changes[0])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.Area == app.Staged && len(s.Diff.Hunks) == hunks
	})
	return state
}

func TestUnstageHunkRestoresOnlyThatHunkInTheIndex(t *testing.T) {
	root, controller := newHunkRepo(t, "note.txt", numberedLines(20))
	replaceLine(t, root, "note.txt", 1, "one changed")
	replaceLine(t, root, "note.txt", 20, "twenty changed")
	git(t, root, "add", "note.txt")
	controller.RefreshSourceControl()
	state := selectedStagedDiff(t, controller, 2)
	change := state.Changes[0]

	if err := controller.UnstageDiffSelection(context.Background(), change, app.DiffSelection{Hunk: 1}); err != nil {
		t.Fatal(err)
	}

	index := git(t, root, "show", ":note.txt")
	if !strings.Contains(index, "one changed\n") || strings.Contains(index, "twenty changed\n") {
		t.Fatalf("index after unstaging hunk 1 = %q", index)
	}
	working := string(mustReadFile(t, filepath.Join(root, "note.txt")))
	if !strings.Contains(working, "one changed\n") || !strings.Contains(working, "twenty changed\n") {
		t.Fatalf("unstaging a hunk changed the working tree: %q", working)
	}
	stagedDiff := git(t, root, "diff", "--cached", "--", "note.txt")
	if !strings.Contains(stagedDiff, "+one changed") || strings.Contains(stagedDiff, "+twenty changed") {
		t.Fatalf("staged diff after unstaging hunk 1 = %q", stagedDiff)
	}
	workingDiff := git(t, root, "diff", "--", "note.txt")
	if !strings.Contains(workingDiff, "+twenty changed") || strings.Contains(workingDiff, "+one changed") {
		t.Fatalf("working diff after unstaging hunk 1 = %q", workingDiff)
	}
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && !s.DiffLoading && s.Diff != nil && s.Selected != nil && s.Selected.Area == app.Staged && len(s.Diff.Hunks) == 1
	})
	if state.Diff.Hunks[0].OldStart != 1 {
		t.Fatalf("staged diff after unstaging hunk 1 = %#v", state.Diff)
	}
}

func TestUnstageSelectedLineKeepsOtherLinesStagedForNewFile(t *testing.T) {
	root, controller := newHunkRepo(t, "base.txt", "base\n")
	writeFile(t, root, "new.txt", "alpha\nbeta\ngamma\n")
	git(t, root, "add", "new.txt")
	controller.RefreshSourceControl()
	state := selectedStagedDiff(t, controller, 1)
	if len(state.Changes) != 1 || state.Changes[0].Status != app.Added {
		t.Fatalf("staged new file changes = %#v", state.Changes)
	}
	selection := app.DiffSelection{Hunk: 0, Lines: &app.LineSelection{Side: app.NewLines, Start: 2, End: 2}}

	if err := controller.UnstageDiffSelection(context.Background(), state.Changes[0], selection); err != nil {
		t.Fatal(err)
	}

	index := git(t, root, "show", ":new.txt")
	if !strings.Contains(index, "alpha\n") || strings.Contains(index, "beta\n") || !strings.Contains(index, "gamma\n") {
		t.Fatalf("index after unstaging one line of a new file = %q", index)
	}
	working := string(mustReadFile(t, filepath.Join(root, "new.txt")))
	if working != "alpha\nbeta\ngamma\n" {
		t.Fatalf("unstaging a line changed the working tree: %q", working)
	}
}

func TestUnstageEveryLineRemovesTheIndexEntryForANewFile(t *testing.T) {
	root, controller := newHunkRepo(t, "base.txt", "base\n")
	writeFile(t, root, "new.txt", "alpha\nbeta\n")
	git(t, root, "add", "new.txt")
	controller.RefreshSourceControl()
	state := selectedStagedDiff(t, controller, 1)
	change := state.Changes[0]

	if err := controller.UnstageDiffSelection(context.Background(), change, app.DiffSelection{Hunk: 0}); err != nil {
		t.Fatal(err)
	}

	if listed := git(t, root, "ls-files", "--", "new.txt"); listed != "" {
		t.Fatalf("index entry after unstaging all new-file lines = %q", listed)
	}
	working := string(mustReadFile(t, filepath.Join(root, "new.txt")))
	if working != "alpha\nbeta\n" {
		t.Fatalf("unstaging a new file changed the working tree: %q", working)
	}
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.Untracked
	})
	if state.Selected == nil || state.Selected.Area != app.Untracked {
		t.Fatalf("selected change after unstaging all new-file lines = %#v", state.Selected)
	}
}

func TestDiscardHunkRequiresConfirmationAndRestoresOnlyThatHunk(t *testing.T) {
	root, controller := newHunkRepo(t, "note.txt", numberedLines(20))
	replaceLine(t, root, "note.txt", 1, "one changed")
	replaceLine(t, root, "note.txt", 20, "twenty changed")
	controller.RefreshSourceControl()
	state := selectedWorkingDiff(t, controller, 2)
	change := state.Changes[0]

	confirmation, err := controller.RequestDiscardDiffSelection(change, app.DiffSelection{Hunk: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(confirmation.Impact, "hunk 2") || !strings.Contains(confirmation.Impact, "cannot be undone") {
		t.Fatalf("partial discard confirmation = %+v", confirmation)
	}
	before := string(mustReadFile(t, filepath.Join(root, "note.txt")))
	if !strings.Contains(before, "one changed\n") || !strings.Contains(before, "twenty changed\n") {
		t.Fatalf("requesting partial discard changed the working tree: %q", before)
	}
	controller.CancelDiscard()
	if err := controller.ConfirmDiscard(context.Background(), confirmation); err == nil {
		t.Fatal("canceled partial discard was still confirmed")
	}

	confirmation, err = controller.RequestDiscardDiffSelection(change, app.DiffSelection{Hunk: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDiscard(context.Background(), confirmation); err != nil {
		t.Fatal(err)
	}
	working := string(mustReadFile(t, filepath.Join(root, "note.txt")))
	if !strings.Contains(working, "one changed\n") || !strings.Contains(working, "20\n") || strings.Contains(working, "twenty changed\n") {
		t.Fatalf("working tree after discarding hunk 1 = %q", working)
	}
	if index := git(t, root, "show", ":note.txt"); strings.Contains(index, "one changed") || strings.Contains(index, "twenty changed") {
		t.Fatalf("partial discard changed the index: %q", index)
	}
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && !s.DiffLoading && s.Diff != nil && len(s.Diff.Hunks) == 1
	})
	if state.Diff.Hunks[0].OldStart != 1 || state.Selected == nil || state.Selected.Area != app.WorkingTree {
		t.Fatalf("diff after discarding hunk 1 = %#v selected %#v", state.Diff, state.Selected)
	}
}

func TestPartialStageRejectsStaleDiffSnapshot(t *testing.T) {
	root, controller := newHunkRepo(t, "note.txt", numberedLines(10))
	replaceLine(t, root, "note.txt", 1, "one changed")
	controller.RefreshSourceControl()
	state := selectedWorkingDiff(t, controller, 1)
	change := state.Changes[0]
	replaceLine(t, root, "note.txt", 10, "ten changed")

	err := controller.StageDiffSelection(context.Background(), change, app.DiffSelection{Hunk: 0})
	if err == nil || !strings.Contains(err.Error(), "changed in Git since the diff was loaded") {
		t.Fatalf("stale stage selection error = %v", err)
	}
	if index := git(t, root, "show", ":note.txt"); strings.Contains(index, "one changed") {
		t.Fatalf("stale selection changed the index: %q", index)
	}
}

func TestPartialDiscardRejectsStaleDiffSnapshot(t *testing.T) {
	root, controller := newHunkRepo(t, "note.txt", numberedLines(10))
	replaceLine(t, root, "note.txt", 1, "one changed")
	controller.RefreshSourceControl()
	state := selectedWorkingDiff(t, controller, 1)
	change := state.Changes[0]
	confirmation, err := controller.RequestDiscardDiffSelection(change, app.DiffSelection{Hunk: 0})
	if err != nil {
		t.Fatal(err)
	}
	replaceLine(t, root, "note.txt", 10, "ten changed")

	err = controller.ConfirmDiscard(context.Background(), confirmation)
	if err == nil || !strings.Contains(err.Error(), "changed in Git since the diff was loaded") {
		t.Fatalf("stale partial discard error = %v", err)
	}
	working := string(mustReadFile(t, filepath.Join(root, "note.txt")))
	if !strings.Contains(working, "one changed\n") || !strings.Contains(working, "ten changed\n") {
		t.Fatalf("stale discard changed the working tree: %q", working)
	}
}

func TestStageAllStagesTrackedAndUntrackedChanges(t *testing.T) {
	root, controller := newHunkRepo(t, "tracked.txt", "base\n")
	writeFile(t, root, "tracked.txt", "base\nagent change\n")
	writeFile(t, root, "untracked.txt", "new file\n")
	controller.RefreshSourceControl()
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 2
	})

	if err := controller.StageAll(context.Background()); err != nil {
		t.Fatal(err)
	}

	if index := git(t, root, "show", ":tracked.txt"); index != "base\nagent change\n" {
		t.Fatalf("index for tracked file after Stage All = %q", index)
	}
	if index := git(t, root, "show", ":untracked.txt"); index != "new file\n" {
		t.Fatalf("index for untracked file after Stage All = %q", index)
	}
	working := string(mustReadFile(t, filepath.Join(root, "tracked.txt")))
	if working != "base\nagent change\n" {
		t.Fatalf("Stage All changed the tracked working tree: %q", working)
	}
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 2
	})
	for _, change := range state.Changes {
		if change.Area != app.Staged {
			t.Fatalf("change after Stage All = %#v", state.Changes)
		}
	}
}

func TestStageAllRejectsTheWholeBatchWhenAnyPathHasUnsavedEdits(t *testing.T) {
	root, controller := newHunkRepo(t, "a.txt", "a base\n")
	writeFile(t, root, "a.txt", "a changed\n")
	writeFile(t, root, "b.txt", "b changed\n")
	git(t, root, "add", "b.txt")
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 2
	})
	controller.SelectChange(state.Changes[0])
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil
	})
	if err := controller.EditDiff("a unsaved\n"); err != nil {
		t.Fatal(err)
	}
	beforeIndex := git(t, root, "show", ":b.txt")

	err := controller.StageAll(context.Background())
	if err == nil || !strings.Contains(err.Error(), "unsaved edits") {
		t.Fatalf("Stage All with an unsaved edit error = %v", err)
	}
	if after := git(t, root, "show", ":b.txt"); after != beforeIndex {
		t.Fatalf("rejected Stage All changed the index: before %q after %q", beforeIndex, after)
	}
	if stagedPaths := git(t, root, "diff", "--cached", "--name-only"); strings.Contains(stagedPaths, "a.txt") {
		t.Fatalf("rejected Stage All staged a.txt: %q", stagedPaths)
	}
}

func TestUnstageAllRestoresTheIndexAndKeepsWorkingTreeBytes(t *testing.T) {
	root, controller := newHunkRepo(t, "tracked.txt", "base\n")
	writeFile(t, root, "tracked.txt", "base\nagent change\n")
	writeFile(t, root, "untracked.txt", "new file\n")
	controller.RefreshSourceControl()
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 2
	})
	if err := controller.StageAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 2 && s.Changes[0].Area == app.Staged
	})

	if err := controller.UnstageAll(context.Background()); err != nil {
		t.Fatal(err)
	}

	if index := git(t, root, "show", ":tracked.txt"); index != "base\n" {
		t.Fatalf("index for tracked file after Unstage All = %q", index)
	}
	if listed := git(t, root, "ls-files", "--", "untracked.txt"); listed != "" {
		t.Fatalf("new file stayed in the index after Unstage All: %q", listed)
	}
	if working := string(mustReadFile(t, filepath.Join(root, "tracked.txt"))); working != "base\nagent change\n" {
		t.Fatalf("Unstage All changed the tracked working tree: %q", working)
	}
	if working := string(mustReadFile(t, filepath.Join(root, "untracked.txt"))); working != "new file\n" {
		t.Fatalf("Unstage All changed the untracked file: %q", working)
	}
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 2
	})
	for _, change := range state.Changes {
		if change.Area == app.Staged {
			t.Fatalf("change after Unstage All = %#v", state.Changes)
		}
	}
	if state.Selected == nil || state.Selected.Area != app.WorkingTree {
		t.Fatalf("selected change after Unstage All = %#v", state.Selected)
	}
}

func TestUnstageAllWorksBeforeTheFirstCommit(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "first.txt", "first\n")
	git(t, root, "add", "first.txt")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.Staged
	})

	if err := controller.UnstageAll(context.Background()); err != nil {
		t.Fatal(err)
	}

	if listed := git(t, root, "ls-files", "--", "first.txt"); listed != "" {
		t.Fatalf("index before first commit after Unstage All = %q", listed)
	}
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.Untracked
	})
	if state.Selected == nil || state.Selected.Area != app.Untracked {
		t.Fatalf("selected change before first commit = %#v", state.Selected)
	}
}

func TestPartialStageRejectsUnsavedEditsWithoutTouchingTheIndex(t *testing.T) {
	root, controller := newHunkRepo(t, "note.txt", numberedLines(10))
	replaceLine(t, root, "note.txt", 1, "one changed")
	controller.RefreshSourceControl()
	state := selectedWorkingDiff(t, controller, 1)
	before := git(t, root, "show", ":note.txt")
	if err := controller.EditDiff("precious unsaved\n"); err != nil {
		t.Fatal(err)
	}

	err := controller.StageDiffSelection(context.Background(), state.Changes[0], app.DiffSelection{Hunk: 0})
	if err == nil || !strings.Contains(err.Error(), "unsaved edits") {
		t.Fatalf("partial stage with an unsaved edit error = %v", err)
	}
	if after := git(t, root, "show", ":note.txt"); after != before {
		t.Fatalf("rejected partial stage changed the index: before %q after %q", before, after)
	}
	if got := controller.SourceControlState().Document.Text; got != "precious unsaved\n" {
		t.Fatalf("rejected partial stage lost the draft: %q", got)
	}
}

func TestPartialStageRejectsBinaryDiff(t *testing.T) {
	root, controller := newHunkRepo(t, "bin.dat", "text\n")
	writeFile(t, root, "bin.dat", "text\x00binary\n")
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.WorkingTree
	})
	controller.SelectChange(state.Changes[0])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.Binary
	})

	err := controller.StageDiffSelection(context.Background(), state.Changes[0], app.DiffSelection{Hunk: 0})
	if err == nil || !strings.Contains(err.Error(), "binary") {
		t.Fatalf("partial stage of a binary diff error = %v", err)
	}
	if index := git(t, root, "show", ":bin.dat"); index != "text\n" {
		t.Fatalf("binary rejection changed the index: %q", index)
	}
}

func TestPartialStageRejectsOversizeText(t *testing.T) {
	root, controller := newHunkRepo(t, "large.txt", "base\n")
	writeFile(t, root, "large.txt", "base\n"+strings.Repeat("a", 8*1024*1024))
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.WorkingTree
	})
	controller.SelectChange(state.Changes[0])
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil
	})

	err := controller.StageDiffSelection(context.Background(), state.Changes[0], app.DiffSelection{Hunk: 0})
	var tooLarge *app.TextTooLargeError
	if !errors.As(err, &tooLarge) {
		t.Fatalf("partial stage of an oversize file error = %v, want TextTooLargeError", err)
	}
	if index := git(t, root, "show", ":large.txt"); index != "base\n" {
		t.Fatalf("oversize rejection changed the index: %q", index)
	}
}

func TestPartialOperationsRejectConflictPaths(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"file.txt": {"base\n", "current\n", "incoming\n"},
	})
	defer controller.Close()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.Conflicts
	})
	change := state.Changes[0]
	before := git(t, root, "ls-files", "-u", "--", "file.txt")

	err := controller.StageDiffSelection(context.Background(), change, app.DiffSelection{Hunk: 0})
	if err == nil || !strings.Contains(err.Error(), "conflict path") {
		t.Fatalf("partial stage of a conflict path error = %v", err)
	}
	if after := git(t, root, "ls-files", "-u", "--", "file.txt"); after != before {
		t.Fatalf("rejected conflict stage changed unmerged entries: before %q after %q", before, after)
	}
	if err := controller.StageAll(context.Background()); err == nil || !strings.Contains(err.Error(), "conflict markers") {
		t.Fatalf("Stage All with an unresolved conflict error = %v", err)
	}
	if after := git(t, root, "ls-files", "-u", "--", "file.txt"); after != before {
		t.Fatalf("rejected Stage All changed unmerged entries: before %q after %q", before, after)
	}
}

func TestUnstageAllRejectsConflictPathsWithoutResettingThem(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"file.txt": {"base\n", "current\n", "incoming\n"},
	})
	defer controller.Close()
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.Conflicts
	})
	before := git(t, root, "ls-files", "-u", "--", "file.txt")

	err := controller.UnstageAll(context.Background())
	if err == nil || !strings.Contains(err.Error(), "conflict path") {
		t.Fatalf("Unstage All with a conflict error = %v", err)
	}
	if after := git(t, root, "ls-files", "-u", "--", "file.txt"); after != before {
		t.Fatalf("rejected Unstage All cleared unmerged entries: before %q after %q", before, after)
	}
}

func TestPartialUnstageRejectsRenamedPath(t *testing.T) {
	root, controller := newHunkRepo(t, "before.txt", "one\ntwo\n")
	git(t, root, "mv", "before.txt", "after.txt")
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.Staged && s.Changes[0].Status == app.Renamed
	})

	err := controller.UnstageDiffSelection(context.Background(), state.Changes[0], app.DiffSelection{Hunk: 0})
	if err == nil || !strings.Contains(err.Error(), "per-hunk unstaging is unavailable") {
		t.Fatalf("partial unstage of a renamed path error = %v", err)
	}
	if listed := git(t, root, "diff", "--cached", "--name-status"); !strings.Contains(listed, "R100") {
		t.Fatalf("rejected partial unstage changed the rename: %q", listed)
	}
}
