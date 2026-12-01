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

func TestTagsPanelPushesAllTagsOnlyAfterConfirmation(t *testing.T) {
	parent := t.TempDir()
	remote := filepath.Join(parent, "remote.git")
	root := filepath.Join(parent, "work")
	desktopGit(t, parent, "init", "--bare", remote)
	desktopGit(t, parent, "clone", remote, root)
	desktopGit(t, root, "config", "user.name", "bygit tests")
	desktopGit(t, root, "config", "user.email", "tests@example.invalid")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	desktopGit(t, root, "push", "-u", "origin", "HEAD")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.CreateTag(context.Background(), "v1.0.0", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := controller.CreateTag(context.Background(), "v2.0.0", "", "Release"); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	confirmations := 0
	allow := false
	shell.confirmPushAllTags = func(confirmation app.PushAllTagsConfirmation) (bool, error) {
		confirmations++
		if confirmation.Remote != "origin" || len(confirmation.Tags) != 2 || !strings.Contains(confirmation.Impact, "origin") {
			t.Fatalf("push-all confirmation = %+v", confirmation)
		}
		return allow, nil
	}
	tt := ui.NewTester(shell.view, 1500, 1100)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.IsRepository })
	tt.Frame()
	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Push all tags to origin") {
		t.Fatalf("all-tags control missing: %v", tt.Texts())
	}
	if err := tt.Click("Push all tags to origin"); err != nil {
		t.Fatal(err)
	}
	if confirmations != 1 {
		t.Fatalf("confirmation count = %d, want 1", confirmations)
	}
	if got := strings.TrimSpace(desktopGit(t, remote, "tag", "--list")); got != "" {
		t.Fatalf("canceled UI all-tags push published %q", got)
	}

	allow = true
	tt.Frame()
	if err := tt.Click("Push all tags to origin"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := strings.Fields(desktopGit(t, remote, "tag", "--list")); len(got) != 2 || got[0] != "v1.0.0" || got[1] != "v2.0.0" {
		t.Fatalf("remote tags after UI push = %v", got)
	}
	if got := strings.TrimSpace(desktopGit(t, remote, "cat-file", "-t", "refs/tags/v2.0.0")); got != "tag" {
		t.Fatalf("remote annotated tag object type = %q", got)
	}
	state := controller.Snapshot()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Pushed all tags to origin" {
		t.Fatalf("UI all-tags notification = %+v", state.Notification)
	}
}

func TestTagsPanelReportsNoTagsWithoutAskingForConfirmation(t *testing.T) {
	root := t.TempDir()
	desktopGit(t, root, "init")
	desktopGit(t, root, "config", "user.name", "bygit tests")
	desktopGit(t, root, "config", "user.email", "tests@example.invalid")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	confirmations := 0
	shell.confirmPushAllTags = func(app.PushAllTagsConfirmation) (bool, error) {
		confirmations++
		return true, nil
	}
	tt := ui.NewTester(shell.view, 1500, 1100)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.IsRepository })
	tt.Frame()
	if err := tt.Click("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Push all tags to origin"); err != nil {
		t.Fatal(err)
	}
	if confirmations != 0 {
		t.Fatalf("no-tags push asked for %d confirmations", confirmations)
	}
	state := controller.Snapshot()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "No tags to push to origin" {
		t.Fatalf("no-tags UI notification = %+v", state.Notification)
	}
}

func TestRemotesFollowTagsCheckboxFollowsReachableAnnotatedTags(t *testing.T) {
	parent := t.TempDir()
	remote := filepath.Join(parent, "remote.git")
	root := filepath.Join(parent, "work")
	desktopGit(t, parent, "init", "--bare", remote)
	desktopGit(t, parent, "clone", remote, root)
	desktopGit(t, root, "config", "user.name", "bygit tests")
	desktopGit(t, root, "config", "user.email", "tests@example.invalid")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	desktopGit(t, root, "push", "-u", "origin", "HEAD")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "commit", "-am", "local")
	head := strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	desktopGit(t, root, "tag", "-a", "release", "-m", "release")
	desktopGit(t, root, "tag", "lightweight")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1500, 1100)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.IsRepository })
	if err := tt.Click("Remotes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Follow tags") {
		t.Fatalf("follow-tags control missing: %v", tt.Texts())
	}
	if err := tt.Click("Follow tags"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Push"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := strings.Fields(desktopGit(t, remote, "tag", "--list")); len(got) != 1 || got[0] != "release" {
		t.Fatalf("remote tags after UI follow-tags push = %v", got)
	}
	if got := strings.TrimSpace(desktopGit(t, remote, "cat-file", "-t", "refs/tags/release")); got != "tag" {
		t.Fatalf("followed tag object type = %q", got)
	}
	if got := strings.TrimSpace(desktopGit(t, remote, "rev-parse", "refs/tags/release^{}")); got != head {
		t.Fatalf("followed tag target = %q, want %q", got, head)
	}
}
