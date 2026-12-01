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

func openDiffTestProject(t *testing.T) *app.Controller {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	var base strings.Builder
	for i := 1; i <= 60; i++ {
		fmt.Fprintf(&base, "line %02d\n", i)
	}
	writeFile(t, root, "note.txt", base.String())
	writeFile(t, root, "other.txt", "first\nsecond\nthird\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	changed := strings.Replace(base.String(), "line 10\n", "line 10 changed\n", 1)
	changed = strings.Replace(changed, "line 50\n", "line 50 changed\n", 1)
	writeFile(t, root, "note.txt", changed)
	writeFile(t, root, "other.txt", "first\nsecond changed\nthird\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { controller.Close() })
	controller.RefreshSourceControl()
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 2
	})
	return controller
}

func selectDiffChange(t *testing.T, controller *app.Controller, path string) app.SourceControlState {
	t.Helper()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 2
	})
	var change app.Change
	for _, candidate := range state.Changes {
		if candidate.Path == path {
			change = candidate
			break
		}
	}
	if change.Path == "" {
		t.Fatalf("change %q missing from %#v", path, state.Changes)
	}
	controller.SelectChange(change)
	return waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.Path == path
	})
}

func TestDiffLayoutDefaultsToSplitAndExplicitInlinePersists(t *testing.T) {
	controller := openDiffTestProject(t)
	state := selectDiffChange(t, controller, "note.txt")
	if state.Diff.Layout != app.Split {
		t.Fatalf("default diff layout = %v, want Split", state.Diff.Layout)
	}

	controller.SetDiffLayout(app.Inline)
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && s.Diff.Layout == app.Inline
	})
	inlineSnapshot := state.Diff.Snapshot
	if inlineSnapshot == "" {
		t.Fatal("diff snapshot is empty")
	}

	state = selectDiffChange(t, controller, "other.txt")
	if state.Diff.Layout != app.Inline {
		t.Fatalf("explicit Inline did not survive a file switch: layout %v", state.Diff.Layout)
	}

	controller.RefreshSourceControl()
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading })
	state = selectDiffChange(t, controller, "note.txt")
	if state.Diff.Layout != app.Inline {
		t.Fatalf("explicit Inline did not survive a refresh: layout %v", state.Diff.Layout)
	}
	if state.Diff.Snapshot != inlineSnapshot {
		t.Fatalf("layout preference altered diff content: %q -> %q", inlineSnapshot, state.Diff.Snapshot)
	}

	controller.SetDiffLayout(app.Split)
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && s.Diff.Layout == app.Split
	})
	state = selectDiffChange(t, controller, "other.txt")
	if state.Diff.Layout != app.Split {
		t.Fatalf("explicit Split did not survive a file switch: layout %v", state.Diff.Layout)
	}
}

func TestCollapseUnchangedRegionsKeepsContextAndEditing(t *testing.T) {
	controller := openDiffTestProject(t)
	state := selectDiffChange(t, controller, "note.txt")
	if len(state.Diff.Hunks) != 2 {
		t.Fatalf("default context produced %d hunks, want 2", len(state.Diff.Hunks))
	}
	if state.Diff.ExpandUnchanged {
		t.Fatal("unchanged regions start collapsed")
	}
	snapshot := state.Diff.Snapshot
	hunks := len(state.Diff.Hunks)

	controller.SetDiffExpandUnchanged(true)
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && s.Diff.ExpandUnchanged
	})
	if state.Diff.Snapshot != snapshot || len(state.Diff.Hunks) != hunks || state.Diff.ContextLines != 3 {
		t.Fatalf("expanding presentation reloaded or changed the diff: %#v", state.Diff)
	}

	controller.SetDiffExpandUnchanged(false)
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && !s.Diff.ExpandUnchanged
	})
	if state.Diff.Snapshot != snapshot || len(state.Diff.Hunks) != hunks {
		t.Fatalf("collapsing presentation reloaded or changed the diff: %#v", state.Diff)
	}

	edited := strings.Replace(state.Diff.CurrentText, "line 10 changed", "line 10 edited", 1)
	if err := controller.EditDiff(edited); err != nil {
		t.Fatalf("edit while collapsed: %v", err)
	}
	if !controller.Snapshot().Diff.Dirty {
		t.Fatal("collapsed diff did not accept an edit")
	}
	if err := controller.SaveDiff(context.Background()); err != nil {
		t.Fatalf("save while collapsed: %v", err)
	}
	root := controller.Snapshot().Project.Root
	if contents, err := os.ReadFile(filepath.Join(root, "note.txt")); err != nil || !strings.Contains(string(contents), "line 10 edited\n") {
		t.Fatalf("save while collapsed wrote %q, %v", contents, err)
	}
}

func TestExpandDiffContextAndPresentationCollapseAreIndependent(t *testing.T) {
	controller := openDiffTestProject(t)
	state := selectDiffChange(t, controller, "note.txt")
	controller.ExpandDiffContext()
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.ContextLines > 3
	})
	if !state.Diff.ExpandUnchanged {
		t.Fatal("loading the whole file should present unchanged regions expanded")
	}
	snapshot := state.Diff.Snapshot
	controller.SetDiffExpandUnchanged(false)
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && !s.Diff.ExpandUnchanged
	})
	if state.Diff.Snapshot != snapshot || state.Diff.ContextLines <= 3 {
		t.Fatalf("collapsing whole-file context changed the loaded diff: %#v", state.Diff)
	}
	controller.SetDiffExpandUnchanged(true)
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && s.Diff.ExpandUnchanged
	})
	if state.Diff.Snapshot != snapshot {
		t.Fatal("re-expanding changed the loaded diff")
	}
}

func TestDiffChangeSummaryDescribesRealGitHunks(t *testing.T) {
	controller := openDiffTestProject(t)
	state := selectDiffChange(t, controller, "note.txt")
	if len(state.Diff.Hunks) != 2 {
		t.Fatalf("hunks = %d, want 2", len(state.Diff.Hunks))
	}
	first := state.Diff.ChangeSummary(0)
	if !strings.HasPrefix(first, "Change 1 of 2:") || !strings.Contains(first, "old line 10") || !strings.Contains(first, "new line 10") {
		t.Fatalf("first change summary = %q", first)
	}
	second := state.Diff.ChangeSummary(1)
	if !strings.HasPrefix(second, "Change 2 of 2:") || !strings.Contains(second, "line 50") {
		t.Fatalf("second change summary = %q", second)
	}
	if got := state.Diff.ChangeSummary(-1); got != "" {
		t.Fatalf("negative change summary = %q, want empty", got)
	}
	if got := state.Diff.ChangeSummary(2); got != "" {
		t.Fatalf("out-of-range change summary = %q, want empty", got)
	}
}

func TestDiffChangeSummarySplitsMergedGitHunkIntoChanges(t *testing.T) {
	controller := openDiffTestProject(t)
	var merged strings.Builder
	for i := 1; i <= 60; i++ {
		switch i {
		case 10:
			fmt.Fprintln(&merged, "line 10 changed")
		case 15:
			fmt.Fprintln(&merged, "line 15 changed")
		default:
			fmt.Fprintf(&merged, "line %02d\n", i)
		}
	}
	writeFile(t, controller.Snapshot().Project.Root, "note.txt", merged.String())
	controller.RefreshSourceControl()
	state := selectDiffChange(t, controller, "note.txt")
	if len(state.Diff.Hunks) != 1 {
		t.Fatalf("close changes produced %d Git hunks, want 1 merged hunk", len(state.Diff.Hunks))
	}
	if got := state.Diff.ChangeSummary(0); !strings.Contains(got, "Change 1 of 2:") || !strings.Contains(got, "old line 10") {
		t.Fatalf("first change inside merged hunk = %q", got)
	}
	if got := state.Diff.ChangeSummary(1); !strings.Contains(got, "Change 2 of 2:") || !strings.Contains(got, "old line 15") {
		t.Fatalf("second change inside merged hunk = %q", got)
	}
	if got := state.Diff.ChangeSummary(2); got != "" {
		t.Fatalf("summary past the merged hunk's changes = %q, want empty", got)
	}
}

func TestDiffLayoutAndCollapseSurviveLargeDiffReload(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	var base strings.Builder
	for i := 1; i <= 1000; i++ {
		fmt.Fprintf(&base, "row %04d\n", i)
	}
	writeFile(t, root, "large.txt", base.String())
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	changed := strings.Replace(base.String(), "row 0020\n", "row 0020 changed\n", 1)
	changed = strings.Replace(changed, "row 0980\n", "row 0980 changed\n", 1)
	writeFile(t, root, "large.txt", changed)

	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { controller.Close() })
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1
	})
	controller.SelectChange(state.Changes[0])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.Path == "large.txt"
	})
	if len(state.Diff.Hunks) != 2 || state.Diff.Layout != app.Split {
		t.Fatalf("large diff has %d hunks, layout %v", len(state.Diff.Hunks), state.Diff.Layout)
	}
	snapshot := state.Diff.Snapshot

	controller.SetDiffLayout(app.Inline)
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && s.Diff.Layout == app.Inline
	})
	controller.SetDiffExpandUnchanged(true)
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && s.Diff.ExpandUnchanged
	})
	if state.Diff.Snapshot != snapshot {
		t.Fatal("presentation choices changed the large diff content")
	}

	controller.RefreshSourceControl()
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading })
	controller.SelectChange(state.Changes[0])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.Path == "large.txt"
	})
	if len(state.Diff.Hunks) != 2 || state.Diff.Layout != app.Inline || !state.Diff.ExpandUnchanged {
		t.Fatalf("reload lost diff reading state: %#v", state.Diff)
	}
	if state.Diff.Snapshot != snapshot {
		t.Fatalf("reload changed unchanged large-diff content: %q -> %q", snapshot, state.Diff.Snapshot)
	}
}

func TestDiffChangeSummarySplitsRunsInsideOneHunk(t *testing.T) {
	diff := &app.DiffView{Hunks: []app.DiffHunk{{
		OldStart: 10, OldLines: 6, NewStart: 10, NewLines: 6, Section: "func main()",
		Lines: []app.DiffLine{
			{Kind: app.DeletedLine, OldNumber: 10},
			{Kind: app.AddedLine, NewNumber: 10},
			{Kind: app.ContextLine, OldNumber: 11, NewNumber: 11},
			{Kind: app.DeletedLine, OldNumber: 15},
			{Kind: app.AddedLine, NewNumber: 15},
		},
	}}}
	if got, want := diff.ChangeSummary(0), "Change 1 of 2: replaced old line 10 with new line 10, func main()."; got != want {
		t.Fatalf("first run summary = %q, want %q", got, want)
	}
	if got, want := diff.ChangeSummary(1), "Change 2 of 2: replaced old line 15 with new line 15, func main()."; got != want {
		t.Fatalf("second run summary = %q, want %q", got, want)
	}
	if got := diff.ChangeSummary(2); got != "" {
		t.Fatalf("summary after the last run = %q, want empty", got)
	}
}

func TestDiffChangeSummaryWordsAdditionsAndDeletions(t *testing.T) {
	diff := &app.DiffView{Hunks: []app.DiffHunk{
		{OldStart: 3, OldLines: 0, NewStart: 4, NewLines: 2, Lines: []app.DiffLine{
			{Kind: app.AddedLine, NewNumber: 4},
			{Kind: app.AddedLine, NewNumber: 5},
		}},
		{OldStart: 8, OldLines: 1, NewStart: 9, NewLines: 0, Lines: []app.DiffLine{
			{Kind: app.DeletedLine, OldNumber: 8},
		}},
		{OldStart: 12, OldLines: 2, NewStart: 12, NewLines: 2, Section: "func main()", Lines: []app.DiffLine{
			{Kind: app.DeletedLine, OldNumber: 12},
			{Kind: app.AddedLine, NewNumber: 12},
			{Kind: app.DeletedLine, OldNumber: 13},
			{Kind: app.AddedLine, NewNumber: 13},
		}},
	}}
	if got, want := diff.ChangeSummary(0), "Change 1 of 3: added new lines 4 to 5."; got != want {
		t.Fatalf("addition summary = %q, want %q", got, want)
	}
	if got, want := diff.ChangeSummary(1), "Change 2 of 3: deleted old line 8."; got != want {
		t.Fatalf("deletion summary = %q, want %q", got, want)
	}
	if got, want := diff.ChangeSummary(2), "Change 3 of 3: replaced old lines 12 to 13 with new lines 12 to 13, func main()."; got != want {
		t.Fatalf("replacement summary = %q, want %q", got, want)
	}
}
