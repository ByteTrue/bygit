package desktop

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func TestSourceControlBranchesAndHistoryUseSharedController(t *testing.T) {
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
	desktopGit(t, root, "commit", "-am", "feature version")
	desktopGit(t, root, "checkout", main)
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	allowDelete := false
	shell.confirmBranchDelete = func(app.BranchDeleteConfirmation) (bool, error) { return allowDelete, nil }
	tt := ui.NewTester(shell.view, 1500, 900)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.CurrentBranch == main })
	tt.Frame()
	if !tt.HasText("Current: " + main) {
		t.Fatalf("current branch is not visible: %v", tt.Texts())
	}

	if err := tt.Click("Branch name"); err != nil {
		t.Fatalf("branch input is missing: %v", err)
	}
	tt.Type("created")
	if err := tt.Click("New Branch"); err != nil {
		t.Fatalf("New Branch is missing: %v", err)
	}
	desktopGit(t, root, "rev-parse", "--verify", "refs/heads/created")
	if got := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current")); got != main {
		t.Fatalf("New Branch switched to %q", got)
	}
	tt.Frame()
	if err := tt.Click("feature"); err != nil {
		t.Fatalf("branch switch control is missing: %v; texts=%v", err, tt.Texts())
	}
	if got := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current")); got != "feature" {
		t.Fatalf("UI switch current = %q", got)
	}

	if err := tt.Click("Branch name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("renamed")
	if err := tt.Click("Rename Current"); err != nil {
		t.Fatalf("Rename Current is missing: %v", err)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current")); got != "renamed" {
		t.Fatalf("UI rename current = %q", got)
	}

	tt.Frame()
	if err := tt.Click("History"); err != nil {
		t.Fatalf("History is missing: %v", err)
	}
	if !tt.HasText("feature version") {
		t.Fatalf("commit history is not rendered: %v", tt.Texts())
	}
	latest := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	if err := tt.Click("Diff " + latest[:7]); err != nil {
		t.Fatalf("commit diff control is missing: %v; texts=%v", err, tt.Texts())
	}
	if state := controller.Snapshot(); state.CommitDiff == nil || !strings.Contains(state.CommitDiff.Patch, "+feature") {
		t.Fatalf("UI commit diff = %+v", state.CommitDiff)
	}

	if err := tt.Click("History path"); err != nil {
		t.Fatalf("file history input is missing: %v", err)
	}
	tt.Type("note.txt")
	if err := tt.Click("File History"); err != nil {
		t.Fatalf("File History is missing: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Version " + latest[:7]); err != nil {
		t.Fatalf("historical version control is missing: %v; texts=%v", err, tt.Texts())
	}
	if state := controller.Snapshot(); state.Version == nil || state.Version.Text != "feature\n" {
		t.Fatalf("UI historical version = %+v", state.Version)
	}

	tt.Frame()
	if err := tt.Click("Delete created"); err != nil {
		t.Fatalf("Delete created is missing: %v", err)
	}
	desktopGit(t, root, "rev-parse", "--verify", "refs/heads/created")
	allowDelete = true
	if err := tt.Click("Delete created"); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "-C", root, "rev-parse", "--verify", "refs/heads/created")
	if output, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("confirmed UI deletion retained ref: %s", output)
	}
}
