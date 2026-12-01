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

func TestSourceControlMultiDiffBlameAndTagsUseSharedController(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "Alice"}, {"config", "user.email", "alice@example.invalid"}} {
		desktopGit(t, root, args...)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("first\nsecond\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	desktopGit(t, root, "config", "user.name", "Bob")
	desktopGit(t, root, "config", "user.email", "bob@example.invalid")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("first\nchanged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "commit", "-am", "change second")
	changed := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("first\nchanged\nworking\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	allowDelete := false
	shell.confirmTagDelete = func(app.LocalTagDeleteConfirmation) (bool, error) { return allowDelete, nil }
	allowRemoteDelete := false
	shell.confirmRemoteTagDelete = func(app.RemoteTagDeleteConfirmation) (bool, error) { return allowRemoteDelete, nil }
	tt := ui.NewTester(shell.view, 1500, 1000)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && len(state.Changes) == 1 })
	tt.Frame()
	if err := tt.Click("History path"); err != nil {
		t.Fatal(err)
	}
	tt.Type("note.txt")
	if err := tt.Click("Blame"); err != nil {
		t.Fatalf("Blame control missing: %v", tt.Texts())
	}
	if state := controller.Snapshot(); state.Blame == nil || len(state.Blame.Lines) != 3 {
		t.Fatalf("UI blame = %+v", state.Blame)
	}
	tt.Frame()
	if !tt.HasText("Bob · change second") {
		t.Fatalf("blame attribution is not rendered: %v", tt.Texts())
	}
	if !tt.HasText("Working tree · based on " + changed[:7]) {
		t.Fatalf("working-tree blame base is not rendered: %v", tt.Texts())
	}
	if err := tt.Click("Base diff " + changed[:7]); err != nil {
		t.Fatalf("working-tree blame navigation control missing: %v", tt.Texts())
	}
	if state := controller.Snapshot(); state.CommitDiff == nil || state.CommitDiff.Commit != changed {
		t.Fatalf("UI working-tree blame commit diff = %+v", state.CommitDiff)
	}
	if err := tt.Click("Blame"); err != nil {
		t.Fatalf("Blame control missing after working-tree navigation: %v", tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("Blame diff " + changed[:7]); err != nil {
		t.Fatalf("blame navigation control missing: %v", tt.Texts())
	}
	if state := controller.Snapshot(); state.CommitDiff == nil || state.CommitDiff.Commit != changed {
		t.Fatalf("UI blame commit diff = %+v", state.CommitDiff)
	}

	tt.Frame()
	if err := tt.Click("Multi-Diff"); err != nil {
		t.Fatalf("Multi-Diff control missing: %v", tt.Texts())
	}
	if state := controller.Snapshot(); state.MultiDiff == nil || len(state.MultiDiff.Files) != 1 {
		t.Fatalf("UI multi-diff = %+v", state.MultiDiff)
	}
	tt.Frame()
	if err := tt.Click("Open note.txt"); err != nil {
		t.Fatalf("multi-diff file control missing: %v", tt.Texts())
	}
	waitDesktopState(t, controller, func(state app.State) bool { return state.Diff != nil && !state.DiffLoading })
	if state := controller.Snapshot(); state.MultiDiff != nil || state.Diff == nil || !state.Diff.Editable {
		t.Fatalf("multi-diff editable selection = %+v", state)
	}

	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Tag name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("v1.0.0")
	if err := tt.Click("Tag target"); err != nil {
		t.Fatal(err)
	}
	tt.Type("HEAD")
	if err := tt.Click("Tag message"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Release")
	if err := tt.Click("Create Tag"); err != nil {
		t.Fatalf("Create Tag control missing: %v", tt.Texts())
	}
	if got := strings.TrimSpace(desktopGit(t, root, "cat-file", "-t", "refs/tags/v1.0.0")); got != "tag" {
		t.Fatalf("UI created %q tag, want annotated", got)
	}
	tt.Frame()
	if !tt.HasText("v1.0.0 · annotated · Release · " + changed[:7]) {
		t.Fatalf("tag metadata with target commit is not rendered: %v", tt.Texts())
	}
	if err := tt.Click("Tag diff v1.0.0"); err != nil {
		t.Fatalf("tag diff control missing: %v", tt.Texts())
	}
	if state := controller.Snapshot(); state.CommitDiff == nil || state.CommitDiff.Commit != changed {
		t.Fatalf("UI tag diff = %+v", state.CommitDiff)
	}

	remoteParent := t.TempDir()
	remote := filepath.Join(remoteParent, "remote.git")
	desktopGit(t, remoteParent, "init", "--bare", remote)
	desktopGit(t, root, "remote", "add", "origin", remote)
	tt.Frame()
	if err := tt.Click("Push tag v1.0.0"); err != nil {
		t.Fatalf("tag push control missing: %v", tt.Texts())
	}
	tt.Frame()
	desktopGit(t, remote, "rev-parse", "--verify", "refs/tags/v1.0.0")
	if err := tt.Click("Delete remote tag v1.0.0"); err != nil {
		t.Fatalf("remote tag delete control missing: %v", tt.Texts())
	}
	tt.Frame()
	desktopGit(t, remote, "rev-parse", "--verify", "refs/tags/v1.0.0")
	allowRemoteDelete = true
	if err := tt.Click("Tag diff v1.0.0"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Delete remote tag v1.0.0"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if output, err := exec.Command("git", "-C", remote, "rev-parse", "--verify", "refs/tags/v1.0.0").CombinedOutput(); err == nil {
		t.Fatalf("confirmed UI remote tag deletion retained ref: %s", output)
	}
	desktopGit(t, root, "rev-parse", "--verify", "refs/tags/v1.0.0")

	tt.Frame()
	if err := tt.Click("Delete tag v1.0.0"); err != nil {
		t.Fatalf("tag delete control missing: %v", tt.Texts())
	}
	desktopGit(t, root, "rev-parse", "--verify", "refs/tags/v1.0.0")
	allowDelete = true
	if err := tt.Click("Tag diff v1.0.0"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Delete tag v1.0.0"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	cmd := exec.Command("git", "-C", root, "rev-parse", "--verify", "refs/tags/v1.0.0")
	if output, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("confirmed UI tag deletion retained ref: %s", output)
	}
}
