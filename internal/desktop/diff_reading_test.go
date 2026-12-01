package desktop

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func newDiffReadingRig(t *testing.T) (string, *app.Controller, *shell, *ui.Tester) {
	t.Helper()
	return newDiffReadingRigWithNote(t, func(base string) string {
		changed := strings.Replace(base, "line 10\n", "line 10 changed\n", 1)
		return strings.Replace(changed, "line 50\n", "line 50 changed\n", 1)
	})
}

func newDiffReadingRigWithNote(t *testing.T, change func(string) string) (string, *app.Controller, *shell, *ui.Tester) {
	t.Helper()
	root := t.TempDir()
	runDesktopGit(t, root, "init")
	runDesktopGit(t, root, "config", "user.name", "bygit tests")
	runDesktopGit(t, root, "config", "user.email", "tests@example.invalid")
	var base strings.Builder
	for i := 1; i <= 60; i++ {
		fmt.Fprintf(&base, "line %02d\n", i)
	}
	notePath := filepath.Join(root, "note.txt")
	if err := os.WriteFile(notePath, []byte(base.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "other.txt"), []byte("first\nsecond\nthird\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runDesktopGit(t, root, "add", ".")
	runDesktopGit(t, root, "commit", "-m", "base")
	if err := os.WriteFile(notePath, []byte(change(base.String())), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "other.txt"), []byte("first\nsecond changed\nthird\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	controller := app.NewControllerWithStateDir(t.TempDir())
	t.Cleanup(func() { controller.Close() })
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 2 })
	tt.Frame()
	if err := tt.Click("note.txt"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool { return !s.DiffLoading && s.Diff != nil })
	return root, controller, shell, tt
}

func frameUntil(t *testing.T, tt *ui.Tester, controller *app.Controller, predicate func(app.State) bool) app.State {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		tt.Frame()
		state := controller.Snapshot()
		if predicate(state) {
			return state
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for a rendered desktop state: %#v", state)
		}
	}
}

func TestDiffLayoutAutomaticFollowsRenderedWidthAndExplicitChoiceWins(t *testing.T) {
	_, controller, shell, tt := newDiffReadingRig(t)
	state := frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && !s.DiffLoading && s.Diff.LayoutAutomatic
	})
	if state.Diff.Layout != app.Split {
		t.Fatalf("wide diff layout = %v, want Split for automatic layout", state.Diff.Layout)
	}
	if shell.diff == nil || shell.diff.Layout != editor.DiffSplit {
		t.Fatalf("wide rendered diff layout = %v, want split", shell.diff)
	}

	tt.SetSize(900, 800)
	state = frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && s.Diff.LayoutAutomatic && s.Diff.Layout == app.Inline
	})
	if shell.diff == nil || shell.diff.Layout != editor.DiffUnified {
		t.Fatalf("narrow rendered diff layout = %v, want inline", shell.diff)
	}

	tt.SetSize(1200, 800)
	frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && s.Diff.LayoutAutomatic && s.Diff.Layout == app.Split
	})
	if err := tt.Click("Inline"); err != nil {
		t.Fatal(err)
	}
	state = frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && !s.Diff.LayoutAutomatic && s.Diff.Layout == app.Inline
	})
	if err := tt.Click("Auto"); err != nil {
		t.Fatal(err)
	}
	state = frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && s.Diff.LayoutAutomatic && s.Diff.Layout == app.Split
	})
	tt.SetSize(1400, 800)
	state = frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && s.Diff.LayoutAutomatic && s.Diff.Layout == app.Split
	})
	if shell.diff == nil || shell.diff.Layout != editor.DiffSplit {
		t.Fatalf("automatic wide rendered diff = %v, want split", shell.diff)
	}
	tt.SetSize(900, 800)
	state = frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && s.Diff.LayoutAutomatic && s.Diff.Layout == app.Inline
	})
	if shell.diff == nil || shell.diff.Layout != editor.DiffUnified {
		t.Fatalf("automatic narrow rendered diff = %v, want inline", shell.diff)
	}

	if err := tt.Click("Split"); err != nil {
		t.Fatal(err)
	}
	state = frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && !s.Diff.LayoutAutomatic && s.Diff.Layout == app.Split
	})
	tt.SetSize(1400, 800)
	state = frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && !s.Diff.LayoutAutomatic && s.Diff.Layout == app.Split
	})
	if shell.diff == nil || shell.diff.Layout != editor.DiffSplit {
		t.Fatalf("explicit split rendered diff = %v, want split", shell.diff)
	}

	if err := tt.Click("other.txt"); err != nil {
		t.Fatal(err)
	}
	state = frameUntil(t, tt, controller, func(s app.State) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.Path == "other.txt" && !s.Diff.LayoutAutomatic && s.Diff.Layout == app.Split
	})
	if len(state.Diff.Hunks) != 1 {
		t.Fatalf("other.txt hunks = %d, want 1", len(state.Diff.Hunks))
	}
}

func TestDiffUnchangedRegionsCollapseExpandAndStageFromCollapsedView(t *testing.T) {
	root, controller, shell, tt := newDiffReadingRig(t)
	frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && !s.DiffLoading && len(s.Diff.Hunks) == 2 && !s.Diff.ExpandUnchanged
	})
	if shell.diff == nil {
		t.Fatal("selected diff has no editor state")
	}
	// Three lines of context show at each edge of the gap between the two
	// changes; lines 20 and 40 are inside the collapsed run.
	collapsedTop := shell.diff.LineTop(editor.DiffNew, 20)
	if got := shell.diff.LineTop(editor.DiffNew, 40); got != collapsedTop {
		t.Fatalf("hidden lines have different tops while collapsed: line 20 = %v, line 40 = %v", collapsedTop, got)
	}

	if err := tt.Click("Expand unchanged"); err != nil {
		t.Fatal(err)
	}
	frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && s.Diff.ExpandUnchanged
	})
	expandedTop := shell.diff.LineTop(editor.DiffNew, 20)
	if got := shell.diff.LineTop(editor.DiffNew, 40); got <= expandedTop {
		t.Fatalf("expanded lines did not separate: line 20 = %v, line 40 = %v", expandedTop, got)
	}

	if err := tt.Click("Collapse unchanged"); err != nil {
		t.Fatal(err)
	}
	frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && !s.Diff.ExpandUnchanged
	})
	if got := shell.diff.LineTop(editor.DiffNew, 20); got != shell.diff.LineTop(editor.DiffNew, 40) {
		t.Fatalf("re-collapsed lines are separate: line 20 = %v, line 40 = %v", got, shell.diff.LineTop(editor.DiffNew, 40))
	}

	shell.diff.GoToHunk(0)
	tt.Frame()
	if hunk, inside := shell.diff.CurrentHunk(); hunk != 0 || !inside {
		t.Fatalf("caret is in hunk %d (inside %v), want hunk 0", hunk, inside)
	}
	if err := tt.Click("Stage Hunk"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool {
		return !s.DiffLoading && s.Diff != nil && len(s.Diff.Hunks) == 1
	})
	frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && len(s.Diff.Hunks) == 1
	})
	index := desktopGit(t, root, "show", ":note.txt")
	if !strings.Contains(index, "line 10 changed\n") || strings.Contains(index, "line 50 changed\n") {
		t.Fatalf("Stage Hunk from a collapsed diff wrote index %q", index)
	}
	if !strings.Contains(desktopGit(t, root, "diff", "--cached"), "+line 10 changed") {
		t.Fatal("staged hunk is missing from the real index")
	}
}

func TestDiffChangeNavigationAnnouncesSemanticChange(t *testing.T) {
	_, controller, shell, tt := newDiffReadingRig(t)
	frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && !s.DiffLoading && len(s.Diff.Hunks) == 2
	})
	shell.diff.GoToHunk(0)
	tt.Frame()
	if hunk, inside := shell.diff.CurrentHunk(); hunk != 0 || !inside {
		t.Fatalf("caret is in hunk %d (inside %v), want hunk 0", hunk, inside)
	}

	tt.UseScreenReader()
	tt.Frame()
	tt.Announcements()

	tt.Key(0, ui.KeyF7)
	tt.Frame()
	if hunk, inside := shell.diff.CurrentHunk(); hunk != 1 || !inside {
		t.Fatalf("F7 moved to hunk %d (inside %v), want hunk 1", hunk, inside)
	}
	if got := tt.Announcements(); !containsAnnouncement(got, "Change 2 of 2: replaced old line 50 with new line 50") {
		t.Fatalf("F7 announcements = %q, want the second change's semantics", got)
	}

	tt.Key(ui.Shift, ui.KeyF7)
	tt.Frame()
	if hunk, inside := shell.diff.CurrentHunk(); hunk != 0 || !inside {
		t.Fatalf("Shift+F7 moved to hunk %d (inside %v), want hunk 0", hunk, inside)
	}
	if got := tt.Announcements(); !containsAnnouncement(got, "Change 1 of 2: replaced old line 10 with new line 10") {
		t.Fatalf("Shift+F7 announcements = %q, want the first change's semantics", got)
	}
}

func TestDiffChangeNavigationSplitsOneGitHunkIntoChanges(t *testing.T) {
	_, controller, shell, tt := newDiffReadingRigWithNote(t, func(base string) string {
		base = strings.Replace(base, "line 10\n", "line 10 changed\n", 1)
		return strings.Replace(base, "line 15\n", "line 15 changed\n", 1)
	})
	state := frameUntil(t, tt, controller, func(s app.State) bool {
		return s.Diff != nil && !s.DiffLoading
	})
	if len(state.Diff.Hunks) != 1 {
		t.Fatalf("close changes produced %d Git hunks, want 1 merged hunk", len(state.Diff.Hunks))
	}
	if got := len(shell.diff.Hunks()); got != 2 {
		t.Fatalf("rendered merged hunk has %d changes, want 2", got)
	}
	shell.diff.GoToHunk(0)
	tt.Frame()
	tt.UseScreenReader()
	tt.Frame()
	tt.Announcements()

	tt.Key(0, ui.KeyF7)
	tt.Frame()
	if hunk, inside := shell.diff.CurrentHunk(); hunk != 1 || !inside {
		t.Fatalf("F7 moved to rendered change %d (inside %v), want change 1", hunk, inside)
	}
	if got := tt.Announcements(); !containsAnnouncement(got, "Change 2 of 2: replaced old line 15 with new line 15") {
		t.Fatalf("F7 announcements = %q, want the second change inside one Git hunk", got)
	}
}

func containsAnnouncement(announcements []string, want string) bool {
	for _, announcement := range announcements {
		if strings.Contains(announcement, want) {
			return true
		}
	}
	return false
}
