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

func TestSourceControlMergeUsesSharedController(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		desktopGit(t, root, args...)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	main := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current"))
	desktopGit(t, root, "checkout", "-b", "feature")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("feature\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "commit", "-am", "feature")
	featureHead := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	desktopGit(t, root, "checkout", main)
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1500, 900)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.CurrentBranch == main })
	tt.Frame()

	if err := tt.Click("Merge…"); err != nil {
		t.Fatalf("Merge disclosure is missing: %v; texts=%v", err, tt.Texts())
	}
	if err := tt.Click("Merge revision"); err != nil {
		t.Fatalf("merge revision input is missing: %v; texts=%v", err, tt.Texts())
	}
	tt.Type("feature")
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved draft"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Merge"); err != nil {
		t.Fatalf("Merge action is missing: %v; texts=%v", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("unsaved") {
		t.Fatalf("unsaved merge guard has no UI feedback: %v", tt.Texts())
	}
	if err := controller.EditDocument("base\n"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Merge"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD")); got != featureHead {
		t.Fatalf("UI merge HEAD = %q, want %q", got, featureHead)
	}
	if shell.mergeRevision != "" {
		t.Fatalf("successful merge left revision %q", shell.mergeRevision)
	}
}

func TestSourceControlMergeConflictControlsContinueAndAbort(t *testing.T) {
	for _, operation := range []string{"continue", "abort"} {
		t.Run(operation, func(t *testing.T) {
			root := t.TempDir()
			for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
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
			mainHead := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
			controller := app.NewControllerWithStateDir(t.TempDir())
			defer controller.Close()
			if err := controller.OpenProject(context.Background(), root); err != nil {
				t.Fatal(err)
			}
			shell := newShell(controller)
			shell.run = func(fn func()) { fn() }
			shell.update = func(fn func()) { fn() }
			shell.confirmMergeFinish = func(app.MergeFinishConfirmation) (bool, error) { return true, nil }
			tt := ui.NewTester(shell.view, 1500, 900)
			tt.Frame()
			if err := tt.Click("Source Control"); err != nil {
				t.Fatal(err)
			}
			waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.CurrentBranch == main })
			tt.Frame()
			if err := tt.Click("Merge…"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Merge revision"); err != nil {
				t.Fatal(err)
			}
			tt.Type("feature")
			if err := tt.Click("Merge"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.HasText("Merge in progress:") || !tt.HasText("Could not merge feature") {
				t.Fatalf("conflict controls/diagnostic are missing: %v", tt.Texts())
			}

			if operation == "continue" {
				if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("resolved from UI\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				desktopGit(t, root, "add", "note.txt")
				controller.RefreshSourceControl()
				waitDesktopState(t, controller, func(state app.State) bool {
					return state.Merge.InProgress && state.Merge.AwaitingCommit
				})
				tt.Frame()
				if err := tt.Click("Continue Merge"); err != nil {
					t.Fatalf("Continue Merge is missing: %v; texts=%v", err, tt.Texts())
				}
				if got := desktopGit(t, root, "show", "HEAD:note.txt"); got != "resolved from UI\n" {
					t.Fatalf("UI continued merge blob = %q", got)
				}
				if parents := strings.Fields(desktopGit(t, root, "show", "-s", "--format=%P", "HEAD")); len(parents) != 2 {
					t.Fatalf("UI continued merge parents = %v", parents)
				}
			} else {
				if err := tt.Click("Abort Merge"); err != nil {
					t.Fatalf("Abort Merge is missing: %v; texts=%v", err, tt.Texts())
				}
				if got := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD")); got != mainHead {
					t.Fatalf("UI aborted HEAD = %q, want %q", got, mainHead)
				}
				contents, err := os.ReadFile(filepath.Join(root, "note.txt"))
				if err != nil {
					t.Fatal(err)
				}
				if got := string(contents); got != "ours\n" {
					t.Fatalf("UI aborted disk contents = %q", got)
				}
			}
			if state := controller.SourceControlState(); state.Merge.InProgress {
				t.Fatalf("UI %s left merge state %+v", operation, state.Merge)
			}
		})
	}
}
