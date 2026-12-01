package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func TestSourceControlRemoteManagementUsesSharedController(t *testing.T) {
	root := t.TempDir()
	bare := filepath.Join(t.TempDir(), "remote.git")
	desktopGit(t, root, "init", "-b", "main")
	desktopGit(t, root, "config", "user.name", "bygit tests")
	desktopGit(t, root, "config", "user.email", "tests@example.invalid")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	desktopGit(t, "", "init", "--bare", bare)
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	allowRemoteChange := true
	shell.confirmRemoteChange = func(app.RemoteChange) (bool, error) { return allowRemoteChange, nil }
	tt := ui.NewTester(shell.view, 1500, 1000)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.IsRepository })
	tt.Frame()
	if err := tt.Click("Remotes"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Remote name"); err != nil {
		t.Fatalf("Remote name input is missing: %v", err)
	}
	tt.Type("origin")
	if err := tt.Click("Remote URL"); err != nil {
		t.Fatalf("Remote URL input is missing: %v", err)
	}
	tt.Type(bare)
	if err := tt.Click("Add Remote"); err != nil {
		t.Fatalf("Add Remote is missing: %v", err)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "remote", "get-url", "origin")); got != bare {
		t.Fatalf("UI remote URL = %q, want %q", got, bare)
	}
	tt.Frame()
	if !tt.HasText("origin") || !tt.HasText(bare) {
		t.Fatalf("configured remote is not visible: %v", tt.Texts())
	}
	updated := bare + ".updated"
	shell.remoteURL = updated
	tt.Frame()
	if err := tt.Click("Set URL origin"); err != nil {
		t.Fatalf("Set URL origin is missing: %v", err)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "remote", "get-url", "origin")); got != updated {
		t.Fatalf("UI updated remote URL = %q", got)
	}
	shell.remoteName = "upstream"
	tt.Frame()
	if err := tt.Click("Rename origin"); err != nil {
		t.Fatalf("Rename origin is missing: %v", err)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "remote")); got != "upstream" {
		t.Fatalf("UI renamed remotes = %q", got)
	}
	allowRemoteChange = false
	if err := tt.Click("Remove upstream"); err != nil {
		t.Fatalf("Remove upstream is missing: %v", err)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "remote")); got != "upstream" {
		t.Fatalf("declined confirmation removed remote = %q", got)
	}
	allowRemoteChange = true
	if err := tt.Click("Remove upstream"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "remote")); got != "" {
		t.Fatalf("UI removal retained remotes = %q", got)
	}
}

func TestSourceControlFetchPullPushAndForceConfirmationUseSharedController(t *testing.T) {
	parent := t.TempDir()
	bare := filepath.Join(parent, "remote.git")
	seed := filepath.Join(parent, "seed")
	root := filepath.Join(parent, "work")
	for _, dir := range []string{seed} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	desktopGit(t, "", "init", "--bare", bare)
	desktopGit(t, seed, "init", "-b", "main")
	desktopGit(t, seed, "config", "user.name", "bygit tests")
	desktopGit(t, seed, "config", "user.email", "tests@example.invalid")
	if err := os.WriteFile(filepath.Join(seed, "note.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, seed, "add", "note.txt")
	desktopGit(t, seed, "commit", "-m", "base")
	desktopGit(t, seed, "remote", "add", "origin", bare)
	desktopGit(t, seed, "push", "-u", "origin", "main")
	desktopGit(t, "", "clone", bare, root)
	desktopGit(t, root, "config", "user.name", "bygit tests")
	desktopGit(t, root, "config", "user.email", "tests@example.invalid")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.confirmRemoteChange = func(app.RemoteChange) (bool, error) { return true, nil }
	forceConfirmations := 0
	allowForce := false
	shell.confirmForcePush = func(remote, branch string) (bool, error) {
		forceConfirmations++
		if remote != "origin" || branch != "main" {
			t.Fatalf("force confirmation destination = %s/%s", remote, branch)
		}
		return allowForce, nil
	}
	tt := ui.NewTester(shell.view, 1500, 1100)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.IsRepository })
	tt.Frame()
	if err := tt.Click("Remotes"); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(seed, "note.txt"), []byte("remote\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, seed, "commit", "-am", "remote")
	desktopGit(t, seed, "push")
	if err := tt.Click("Fetch origin"); err != nil {
		t.Fatalf("Fetch origin is missing: %v", err)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "log", "-1", "--format=%s", "origin/main")); got != "remote" {
		t.Fatalf("UI Fetch origin/main subject = %q", got)
	}
	if got, err := os.ReadFile(filepath.Join(root, "note.txt")); err != nil || string(got) != "base\n" {
		t.Fatalf("UI Fetch changed worktree: %q, %v", got, err)
	}
	if err := tt.Click("Pull"); err != nil {
		t.Fatalf("Pull is missing: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(root, "note.txt")); err != nil || string(got) != "remote\n" {
		t.Fatalf("UI Pull worktree = %q, %v", got, err)
	}

	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "commit", "-am", "local")
	tt.Frame()
	if err := tt.Click("Force with lease"); err != nil {
		t.Fatalf("Force with lease is missing: %v", err)
	}
	if err := tt.Click("Push"); err != nil {
		t.Fatalf("Push is missing: %v", err)
	}
	if forceConfirmations != 1 {
		t.Fatalf("declined force confirmations = %d", forceConfirmations)
	}
	if got := strings.TrimSpace(desktopGit(t, bare, "log", "-1", "--format=%s", "main")); got != "remote" {
		t.Fatalf("declined force push changed remote to %q", got)
	}
	allowForce = true
	if err := tt.Click("Push"); err != nil {
		t.Fatal(err)
	}
	if forceConfirmations != 2 {
		t.Fatalf("confirmed force confirmations = %d", forceConfirmations)
	}
	if got := strings.TrimSpace(desktopGit(t, bare, "log", "-1", "--format=%s", "main")); got != "local" {
		t.Fatalf("confirmed UI push remote subject = %q", got)
	}

	desktopGit(t, root, "checkout", "-b", "feature")
	if err := os.WriteFile(filepath.Join(root, "feature.txt"), []byte("feature\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "feature.txt")
	desktopGit(t, root, "commit", "-m", "feature")
	shell.remoteName = "origin"
	shell.remoteBranch = "feature"
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(state app.State) bool {
		return state.CurrentBranch == "feature" && currentUpstream(state) == ""
	})
	tt.Frame()
	if !tt.HasText("No upstream for feature; choose a remote and branch, then Publish Branch.") {
		t.Fatalf("missing publish guidance: %v", tt.Texts())
	}
	if err := tt.Click("Publish Branch"); err != nil {
		t.Fatalf("Publish Branch is missing: %v", err)
	}
	if got := strings.TrimSpace(desktopGit(t, root, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{upstream}")); got != "origin/feature" {
		t.Fatalf("UI publish upstream = %q", got)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return currentUpstream(state) == "origin/feature" })
	tt.Frame()
	if !tt.HasText("Upstream: origin/feature") {
		t.Fatalf("published upstream relation is not visible: %v", tt.Texts())
	}
	if forceConfirmations != 2 {
		t.Fatalf("ordinary publish requested force confirmation: %d", forceConfirmations)
	}

	if err := os.WriteFile(filepath.Join(root, "cancel.txt"), []byte("cancel\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "cancel.txt")
	desktopGit(t, root, "commit", "-m", "cancel me")
	hook := fmt.Sprintf("#!/bin/sh\nprintf 'remote: hook-waiting\\n'\nwhile [ ! -f %q ]; do sleep 0.05; done\n", filepath.Join(parent, "release"))
	if err := os.WriteFile(filepath.Join(bare, "hooks", "pre-receive"), []byte(hook), 0o700); err != nil {
		t.Fatal(err)
	}
	pushResult := make(chan error, 1)
	go func() { pushResult <- controller.Push(context.Background(), app.PushOptions{}) }()
	waitDesktopState(t, controller, func(state app.State) bool {
		return state.RemoteOperation != nil && state.RemoteOperation.Running && strings.Contains(state.RemoteOperation.Progress, "hook-waiting")
	})
	tt.Frame()
	if !tt.HasText("hook-waiting") {
		t.Fatalf("streamed progress is not visible: %v", tt.Texts())
	}
	if err := tt.Click("Cancel Remote Operation"); err != nil {
		t.Fatalf("Cancel Remote Operation is missing: %v", err)
	}
	select {
	case err := <-pushResult:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("UI cancel error = %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("UI cancel did not stop Git")
	}
	notification := controller.Snapshot().Notification
	if notification == nil || notification.Summary != "Push canceled" || !strings.Contains(notification.Detail, "hook-waiting") {
		t.Fatalf("UI cancel notification = %+v", notification)
	}
}
