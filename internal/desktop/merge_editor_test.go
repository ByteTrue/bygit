package desktop

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func TestMergeEditorShowsThreeLabeledVersionsAndCombinesToCompletion(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{
		{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"},
		{"config", "merge.conflictStyle", "diff3"},
	} {
		desktopGit(t, root, args...)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	main := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current"))
	desktopGit(t, root, "checkout", "-b", "feature")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("theirs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "commit", "-am", "theirs")
	desktopGit(t, root, "checkout", main)
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("ours\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "commit", "-am", "ours")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.Merge(context.Background(), "feature", app.MergeOptions{}); err == nil {
		t.Fatal("Merge succeeded despite a conflict")
	}
	var conflict app.Change
	for _, change := range controller.State().Changes {
		if change.Path == "note.txt" && change.Area == app.Conflicts {
			conflict = change
		}
	}
	if conflict.Path == "" {
		t.Fatalf("conflict change missing: %+v", controller.State().Changes)
	}
	controller.SelectChange(conflict)

	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	confirmedFinish := false
	shell.confirmMergeFinish = func(app.MergeFinishConfirmation) (bool, error) { return confirmedFinish, nil }
	tt := ui.NewTester(shell.view, 1500, 900)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool {
		return state.Selected != nil && state.Selected.Path == "note.txt" && !state.DiffLoading
	})
	tt.Frame()
	if err := tt.Click("Merge Editor"); err != nil {
		t.Fatalf("Merge Editor action is missing: %v; texts=%v", err, tt.Texts())
	}
	waitDesktopState(t, controller, func(state app.State) bool {
		return !state.MergeEditorLoading && state.MergeEditor != nil && state.MergeEditor.Path == "note.txt"
	})
	tt.Frame()

	for _, label := range []string{"Base (common ancestor)", "Current (ours)", "Incoming (theirs)", "Result — editable", "Accept Current #1", "Accept Incoming #1", "Accept Both #1"} {
		if !tt.HasText(label) {
			t.Fatalf("Merge Editor lacks %q: %v", label, tt.Texts())
		}
	}
	if !tt.HasText("1 unresolved") {
		t.Fatalf("Merge Editor does not show the unresolved count: %v", tt.Texts())
	}
	if err := tt.Click("Accept Both #1"); err != nil {
		t.Fatalf("Accept Both is missing: %v; texts=%v", err, tt.Texts())
	}
	state := controller.State()
	if state.Document.Text != "ours\ntheirs\n" {
		t.Fatalf("combined result = %q", state.Document.Text)
	}
	if state.MergeEditor == nil || state.MergeEditor.Unresolved != 0 || !state.Document.Dirty {
		t.Fatalf("state after combine = editor %+v document %+v", state.MergeEditor, state.Document)
	}
	tt.Frame()
	if err := tt.Click("Save Result"); err != nil {
		t.Fatalf("Save Result is missing: %v; texts=%v", err, tt.Texts())
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Document.Dirty })
	if got := string(mustReadDesktopFile(t, filepath.Join(root, "note.txt"))); got != "ours\ntheirs\n" {
		t.Fatalf("saved result = %q", got)
	}
	if got := desktopGit(t, root, "ls-files", "-u", "--", "note.txt"); got == "" {
		t.Fatal("Save Result staged the conflict")
	}
	headBefore := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	tt.Frame()
	if err := tt.Click("Mark Resolved"); err != nil {
		t.Fatalf("Mark Resolved is missing: %v; texts=%v", err, tt.Texts())
	}
	state = waitDesktopState(t, controller, func(state app.State) bool {
		return state.Merge.InProgress && state.Merge.AwaitingCommit && state.MergeEditor == nil
	})
	tt.Frame()
	if !tt.HasText("All conflicts resolved. Commit the merge or choose Continue Merge to finish.") {
		t.Fatalf("explicit merge finish hint is missing: %v", tt.Texts())
	}
	if got := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD")); got != headBefore {
		t.Fatal("Mark Resolved committed the merge without an explicit finish")
	}
	if got := desktopGit(t, root, "show", "HEAD:note.txt"); got != "ours\n" {
		t.Fatalf("HEAD changed before the explicit finish: %q", got)
	}
	if err := tt.Click("Continue Merge"); err != nil {
		t.Fatalf("Continue Merge is missing: %v; texts=%v", err, tt.Texts())
	}
	if state := controller.State(); !state.Merge.InProgress || !state.Merge.AwaitingCommit {
		t.Fatalf("canceled finish confirmation changed the merge: %+v", state.Merge)
	}
	confirmedFinish = true
	if err := tt.Click("Continue Merge"); err != nil {
		t.Fatalf("Continue Merge after confirmation is missing: %v; texts=%v", err, tt.Texts())
	}
	state = waitDesktopState(t, controller, func(state app.State) bool { return !state.Merge.InProgress && state.MergeEditor == nil })
	if got := desktopGit(t, root, "show", "HEAD:note.txt"); got != "ours\ntheirs\n" {
		t.Fatalf("completed merge blob = %q", got)
	}
	if parents := strings.Fields(desktopGit(t, root, "show", "-s", "--format=%P", "HEAD")); len(parents) != 2 {
		t.Fatalf("completed merge parents = %v", parents)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "status", "--porcelain")); got != "" {
		t.Fatalf("working tree after completion = %q", got)
	}
}

func desktopModifyDeleteFixture(t *testing.T, currentDeleted bool) (*app.Controller, string) {
	t.Helper()
	root := t.TempDir()
	for _, args := range [][]string{
		{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"},
	} {
		desktopGit(t, root, args...)
	}
	if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "file.txt")
	desktopGit(t, root, "commit", "-m", "base")
	main := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current"))
	desktopGit(t, root, "checkout", "-b", "feature")
	if currentDeleted {
		if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("incoming\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		desktopGit(t, root, "commit", "-am", "modify incoming")
	} else {
		desktopGit(t, root, "rm", "file.txt")
		desktopGit(t, root, "commit", "-m", "delete incoming")
	}
	desktopGit(t, root, "checkout", main)
	if currentDeleted {
		desktopGit(t, root, "rm", "file.txt")
		desktopGit(t, root, "commit", "-m", "delete current")
	} else {
		if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("current\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		desktopGit(t, root, "commit", "-am", "modify current")
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		controller.Close()
		t.Fatal(err)
	}
	if err := controller.Merge(context.Background(), "feature", app.MergeOptions{}); err == nil {
		controller.Close()
		t.Fatal("Merge succeeded despite a modify/delete conflict")
	}
	return controller, root
}

func TestMergeEditorLabelsDeletedSidesAndResolvesBothDirections(t *testing.T) {
	for _, currentDeleted := range []bool{true, false} {
		name := "incoming-deleted"
		if currentDeleted {
			name = "current-deleted"
		}
		t.Run(name, func(t *testing.T) {
			controller, root := desktopModifyDeleteFixture(t, currentDeleted)
			defer controller.Close()
			var conflict app.Change
			for _, change := range controller.State().Changes {
				if change.Path == "file.txt" && change.Area == app.Conflicts {
					conflict = change
				}
			}
			if conflict.Path == "" {
				t.Fatalf("conflict change missing: %+v", controller.State().Changes)
			}
			controller.SelectChange(conflict)
			shell := newShell(controller)
			shell.run = func(fn func()) { fn() }
			shell.update = func(fn func()) { fn() }
			shell.confirmMergeFinish = func(app.MergeFinishConfirmation) (bool, error) { return true, nil }
			tt := ui.NewTester(shell.view, 1500, 900)
			tt.Frame()
			if err := tt.Click("Source Control"); err != nil {
				t.Fatal(err)
			}
			waitDesktopState(t, controller, func(state app.State) bool {
				return state.Selected != nil && state.Selected.Path == "file.txt" && !state.DiffLoading
			})
			tt.Frame()
			shell.openMergeEditor(conflict)
			waitDesktopState(t, controller, func(state app.State) bool {
				return !state.MergeEditorLoading && state.MergeEditor != nil && state.MergeEditor.Path == "file.txt"
			})
			tt.Frame()
			deletedLabel := "Incoming (theirs) — deleted"
			deletedButton := "Resolve as Deleted (incoming)"
			keepButton := "Keep Current Version"
			want := "current\n"
			if currentDeleted {
				deletedLabel = "Current (ours) — deleted"
				deletedButton = "Resolve as Deleted (current)"
				keepButton = "Keep Incoming Version"
				want = "incoming\n"
			}
			for _, label := range []string{deletedLabel, "Deleted in this version.", deletedButton, keepButton} {
				if !tt.HasText(label) {
					t.Fatalf("Merge Editor lacks %q: %v", label, tt.Texts())
				}
			}
			if state := controller.State(); state.Document.Text != want {
				t.Fatalf("initial result = %q, want surviving content %q", state.Document.Text, want)
			}
			headBefore := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
			if currentDeleted {
				if err := tt.Click(deletedButton); err != nil {
					t.Fatalf("deletion action is missing: %v; texts=%v", err, tt.Texts())
				}
			} else {
				if err := tt.Click(keepButton); err != nil {
					t.Fatalf("keep-version action is missing: %v; texts=%v", err, tt.Texts())
				}
				tt.Frame()
				if err := tt.Click("Mark Resolved"); err != nil {
					t.Fatalf("Mark Resolved is missing: %v; texts=%v", err, tt.Texts())
				}
			}
			waitDesktopState(t, controller, func(state app.State) bool {
				return state.Merge.InProgress && state.Merge.AwaitingCommit && state.MergeEditor == nil
			})
			tt.Frame()
			if !tt.HasText("All conflicts resolved. Commit the merge or choose Continue Merge to finish.") {
				t.Fatalf("explicit merge finish hint is missing: %v", tt.Texts())
			}
			if got := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD")); got != headBefore {
				t.Fatal("resolving the final conflict committed the merge without an explicit finish")
			}
			if err := tt.Click("Continue Merge"); err != nil {
				t.Fatalf("Continue Merge is missing: %v; texts=%v", err, tt.Texts())
			}
			waitDesktopState(t, controller, func(state app.State) bool { return !state.Merge.InProgress && state.MergeEditor == nil })
			if currentDeleted {
				if _, err := os.Stat(filepath.Join(root, "file.txt")); !os.IsNotExist(err) {
					t.Fatalf("deleted file still exists: %v", err)
				}
				if got := strings.TrimSpace(desktopGit(t, root, "ls-files", "--", "file.txt")); got != "" {
					t.Fatalf("deleted path remains in the index: %q", got)
				}
				if got := strings.TrimSpace(desktopGit(t, root, "ls-tree", "--name-only", "HEAD", "--", "file.txt")); got != "" {
					t.Fatalf("merge commit still contains the deleted file: %q", got)
				}
			} else {
				if got := string(mustReadDesktopFile(t, filepath.Join(root, "file.txt"))); got != want {
					t.Fatalf("surviving file = %q, want %q", got, want)
				}
				if got := desktopGit(t, root, "show", "HEAD:file.txt"); got != want {
					t.Fatalf("merged blob = %q, want %q", got, want)
				}
			}
			if got := strings.TrimSpace(desktopGit(t, root, "ls-files", "-u", "--", "file.txt")); got != "" {
				t.Fatalf("path remains unmerged: %q", got)
			}
			if got := strings.TrimSpace(desktopGit(t, root, "status", "--porcelain")); got != "" {
				t.Fatalf("working tree after resolution = %q", got)
			}
		})
	}
}

func mustReadDesktopFile(t *testing.T, path string) []byte {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return contents
}
