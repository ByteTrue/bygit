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

	wheelSourceControl(t, tt, "Branch name")
	tt.Type("created")
	wheelSourceControl(t, tt, "New Branch")
	desktopGit(t, root, "rev-parse", "--verify", "refs/heads/created")
	if got := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current")); got != "created" {
		t.Fatalf("New Branch current = %q, want created", got)
	}
	tt.Frame()
	wheelSourceControl(t, tt, "feature")
	if got := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current")); got != "feature" {
		t.Fatalf("UI switch current = %q", got)
	}

	wheelSourceControl(t, tt, "Branch name")
	tt.Type("renamed")
	wheelSourceControl(t, tt, "Rename Current")
	if got := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current")); got != "renamed" {
		t.Fatalf("UI rename current = %q", got)
	}

	tt.Frame()
	wheelSourceControl(t, tt, "History")
	if !tt.HasText("feature version") {
		t.Fatalf("commit history is not rendered: %v", tt.Texts())
	}
	latest := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	wheelSourceControl(t, tt, "Diff "+latest[:7])
	if state := controller.Snapshot(); state.CommitDiff == nil || !strings.Contains(state.CommitDiff.Patch, "+feature") {
		t.Fatalf("UI commit diff = %+v", state.CommitDiff)
	}

	wheelSourceControl(t, tt, "History path")
	tt.Type("note.txt")
	wheelSourceControl(t, tt, "File History")
	tt.Frame()
	wheelSourceControl(t, tt, "Version "+latest[:7])
	if state := controller.Snapshot(); state.Version == nil || state.Version.Text != "feature\n" {
		t.Fatalf("UI historical version = %+v", state.Version)
	}

	tt.Frame()
	wheelSourceControl(t, tt, "Delete created")
	desktopGit(t, root, "rev-parse", "--verify", "refs/heads/created")
	allowDelete = true
	wheelSourceControl(t, tt, "Delete created")
	cmd := exec.Command("git", "-C", root, "rev-parse", "--verify", "refs/heads/created")
	if output, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("confirmed UI deletion retained ref: %s", output)
	}
}

func TestSourceControlBranchStartPointAndCreateOnlyUseController(t *testing.T) {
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
	desktopGit(t, root, "branch", "base")
	desktopGit(t, root, "tag", "release-1")
	baseTip := strings.TrimSpace(desktopGit(t, root, "rev-parse", "base"))
	tagTip := strings.TrimSpace(desktopGit(t, root, "rev-parse", "release-1"))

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

	wheelSourceControl(t, tt, "Branch name")
	tt.Type("from-tag")
	wheelSourceControl(t, tt, "Start point")
	tt.Type("release-1")
	wheelSourceControl(t, tt, "Create only")
	wheelSourceControl(t, tt, "New Branch")
	if got := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current")); got != main {
		t.Fatalf("create-only switched to %q", got)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "rev-parse", "from-tag")); got != tagTip {
		t.Fatalf("from-tag ref = %s, want tag %s", got, tagTip)
	}

	wheelSourceControl(t, tt, "Branch name")
	tt.Type("from-base")
	wheelSourceControl(t, tt, "Start point")
	tt.Type("base")
	wheelSourceControl(t, tt, "Create only")
	wheelSourceControl(t, tt, "New Branch")
	if got := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current")); got != "from-base" {
		t.Fatalf("create-and-switch current = %q", got)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "rev-parse", "from-base")); got != baseTip {
		t.Fatalf("from-base ref = %s, want base %s", got, baseTip)
	}
}

func TestSourceControlUnmergedBranchRequiresForceConfirmation(t *testing.T) {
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
	desktopGit(t, root, "checkout", "-b", "unmerged")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("unmerged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "commit", "-am", "unmerged")
	unmergedTip := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	desktopGit(t, root, "checkout", main)

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	allowForce := false
	var confirmation app.BranchDeleteConfirmation
	shell.confirmBranchDelete = func(candidate app.BranchDeleteConfirmation) (bool, error) {
		confirmation = candidate
		return allowForce, nil
	}
	tt := ui.NewTester(shell.view, 1500, 900)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.CurrentBranch == main })
	tt.Frame()

	wheelSourceControl(t, tt, "Delete unmerged")
	if !confirmation.Unmerged || !strings.Contains(strings.ToLower(confirmation.Impact), "force") {
		t.Fatalf("unmerged confirmation = %+v", confirmation)
	}
	desktopGit(t, root, "rev-parse", "--verify", "refs/heads/unmerged")
	allowForce = true
	wheelSourceControl(t, tt, "Delete unmerged")
	cmd := exec.Command("git", "-C", root, "rev-parse", "--verify", "refs/heads/unmerged")
	if output, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("force-confirmed UI deletion retained ref: %s", output)
	}
	cmd = exec.Command("git", "-C", root, "cat-file", "-e", unmergedTip)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("force deletion removed commit object: %s: %v", output, err)
	}
}

func TestSourceControlRemoteBranchDeletionNeedsConfirmation(t *testing.T) {
	remote := filepath.Join(t.TempDir(), "remote.git")
	if err := os.MkdirAll(remote, 0o755); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, remote, "init", "--bare")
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
	tip := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	desktopGit(t, root, "remote", "add", "origin", remote)
	desktopGit(t, root, "push", "origin", "HEAD:main")
	desktopGit(t, root, "push", "origin", "HEAD:feature")
	desktopGit(t, root, "fetch", "origin")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	allowDelete := false
	var confirmation app.RemoteBranchDeleteConfirmation
	shell.confirmRemoteBranchDelete = func(candidate app.RemoteBranchDeleteConfirmation) (bool, error) {
		confirmation = candidate
		return allowDelete, nil
	}
	tt := ui.NewTester(shell.view, 1500, 900)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool {
		if state.Loading {
			return false
		}
		for _, branch := range state.RemoteBranches {
			if branch.Remote == "origin" && branch.Name == "feature" {
				return true
			}
		}
		return false
	})
	if err := tt.Click("Remotes"); err != nil {
		t.Fatalf("Remotes control is missing: %v", err)
	}
	tt.Frame()

	wheelSourceControl(t, tt, "Delete origin/feature")
	impact := strings.ToLower(confirmation.Impact)
	if confirmation.Remote != "origin" || confirmation.Name != "feature" || !strings.Contains(impact, "collaborator") || !strings.Contains(impact, "local branch") {
		t.Fatalf("remote branch confirmation = %+v", confirmation)
	}
	desktopGit(t, remote, "rev-parse", "--verify", "refs/heads/feature")
	allowDelete = true
	wheelSourceControl(t, tt, "Delete origin/feature")
	cmd := exec.Command("git", "-C", remote, "rev-parse", "--verify", "refs/heads/feature")
	if output, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("confirmed UI remote deletion retained ref: %s", output)
	}
	desktopGit(t, root, "rev-parse", "--verify", "refs/heads/"+main)
	cmd = exec.Command("git", "-C", root, "cat-file", "-e", tip)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("remote deletion removed local commit: %s: %v", output, err)
	}
}
