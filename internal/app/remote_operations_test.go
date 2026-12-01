package app_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"bygit/internal/app"
)

type remoteFixture struct {
	t          *testing.T
	root       string
	remote     string
	seed       string
	controller *app.Controller
}

func newRemoteFixture(t *testing.T) remoteFixture {
	t.Helper()
	base := t.TempDir()
	fixture := remoteFixture{t: t, remote: filepath.Join(base, "remote.git"), seed: filepath.Join(base, "seed"), root: filepath.Join(base, "work")}
	if err := os.Mkdir(fixture.seed, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, base, "init", "--bare", fixture.remote)
	git(t, fixture.seed, "init", "-b", "main")
	fixture.commit("one\n", "one")
	git(t, fixture.seed, "remote", "add", "origin", fixture.remote)
	git(t, fixture.seed, "push", "-u", "origin", "main")
	git(t, base, "clone", fixture.remote, fixture.root)
	controller, err := app.OpenProject(fixture.root)
	if err != nil {
		t.Fatal(err)
	}
	fixture.controller = controller
	t.Cleanup(func() { controller.Close() })
	return fixture
}

func (fixture remoteFixture) commit(contents, message string) {
	fixture.commitAs(fixture.seed, contents, message)
}

func (fixture remoteFixture) commitAs(root, contents, message string) {
	fixture.t.Helper()
	writeFile(fixture.t, root, "note.txt", contents)
	git(fixture.t, root, "add", "note.txt")
	git(fixture.t, root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", message)
}

func TestFetchUpdatesRemoteTrackingWithoutChangingWorktree(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commit("two\n", "two")
	git(t, fixture.seed, "push", "origin", "main")
	want := strings.TrimSpace(git(t, fixture.seed, "rev-parse", "HEAD"))

	if err := fixture.controller.Fetch(context.Background(), "origin"); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if got := strings.TrimSpace(git(t, fixture.root, "rev-parse", "refs/remotes/origin/main")); got != want {
		t.Fatalf("origin/main = %s, want %s", got, want)
	}
	contents, err := os.ReadFile(filepath.Join(fixture.root, "note.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "one\n" {
		t.Fatalf("fetch changed worktree to %q", contents)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Fetched origin" {
		t.Fatalf("fetch notification = %+v", state.Notification)
	}
	if state.RemoteOperation != nil {
		t.Fatalf("operation still active = %+v", state.RemoteOperation)
	}
}

func TestPullMergesUpstreamAndReloadsCleanOpenDocuments(t *testing.T) {
	fixture := newRemoteFixture(t)
	if err := fixture.controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	fixture.commit("two\n", "two")
	git(t, fixture.seed, "push", "origin", "main")

	if err := fixture.controller.Pull(context.Background()); err != nil {
		t.Fatalf("Pull: %v", err)
	}
	contents, err := os.ReadFile(filepath.Join(fixture.root, "note.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "two\n" {
		t.Fatalf("pulled contents = %q", contents)
	}
	state := fixture.controller.SourceControlState()
	if state.Document.Text != "two\n" || state.Document.Dirty {
		t.Fatalf("reloaded document = %+v", state.Document)
	}
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Pulled origin/main" {
		t.Fatalf("pull notification = %+v", state.Notification)
	}
	if len(state.Changes) != 0 || state.RemoteOperation != nil {
		t.Fatalf("post-pull state has changes=%+v operation=%+v", state.Changes, state.RemoteOperation)
	}
}

func TestPullRejectsUnsavedEditorsBeforeContactingRemote(t *testing.T) {
	fixture := newRemoteFixture(t)
	if err := fixture.controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := fixture.controller.EditDocument("unsaved\n"); err != nil {
		t.Fatal(err)
	}
	git(t, fixture.root, "remote", "set-url", "origin", filepath.Join(fixture.root, "missing.git"))

	err := fixture.controller.Pull(context.Background())
	if err == nil || !strings.Contains(err.Error(), "save or discard unsaved changes") {
		t.Fatalf("Pull error = %v", err)
	}
	state := fixture.controller.SourceControlState()
	if state.Document.Text != "unsaved\n" || !state.Document.Dirty {
		t.Fatalf("unsaved document changed = %+v", state.Document)
	}
	if state.RemoteOperation != nil {
		t.Fatalf("operation started = %+v", state.RemoteOperation)
	}
}

func TestConflictedPullReportsFailureAndRefreshesActualConflictState(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	git(t, fixture.root, "config", "pull.rebase", "false")
	localHead := strings.TrimSpace(git(t, fixture.root, "rev-parse", "HEAD"))
	if err := fixture.controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	fixture.commit("remote\n", "remote")
	git(t, fixture.seed, "push", "origin", "main")

	err := fixture.controller.Pull(context.Background())
	if err == nil {
		t.Fatal("conflicted Pull succeeded")
	}
	if got := strings.TrimSpace(git(t, fixture.root, "rev-parse", "HEAD")); got != localHead {
		t.Fatalf("conflicted pull moved HEAD to %s, want %s", got, localHead)
	}
	contents, readErr := os.ReadFile(filepath.Join(fixture.root, "note.txt"))
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !strings.Contains(string(contents), "<<<<<<<") || !strings.Contains(string(contents), "remote") {
		t.Fatalf("conflict contents = %q", contents)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || state.Notification.Summary != "Could not pull origin/main" {
		t.Fatalf("conflict notification = %+v", state.Notification)
	}
	if !strings.Contains(state.Notification.Detail, "CONFLICT") || !strings.Contains(state.Notification.Detail, "Automatic merge failed") {
		t.Fatalf("conflict diagnostics = %q", state.Notification.Detail)
	}
	if len(state.Changes) != 1 || state.Changes[0].Path != "note.txt" || state.Changes[0].Status != app.Conflict {
		t.Fatalf("conflict state = %+v", state.Changes)
	}
	if state.Document.Text != string(contents) || state.Document.Dirty {
		t.Fatalf("conflicted document = %+v, disk = %q", state.Document, contents)
	}
	if state.RemoteOperation != nil {
		t.Fatalf("operation still active = %+v", state.RemoteOperation)
	}
}

func TestPushUsesConfiguredUpstreamByDefault(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	want := strings.TrimSpace(git(t, fixture.root, "rev-parse", "HEAD"))

	if err := fixture.controller.Push(context.Background(), app.PushOptions{}); err != nil {
		t.Fatalf("Push: %v", err)
	}
	if got := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main")); got != want {
		t.Fatalf("remote main = %s, want %s", got, want)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Pushed main to origin" {
		t.Fatalf("push notification = %+v", state.Notification)
	}
	if state.RemoteOperation != nil {
		t.Fatalf("operation still active = %+v", state.RemoteOperation)
	}
}

func TestPushWithoutUpstreamReturnsGuidanceWithoutPublishing(t *testing.T) {
	fixture := newRemoteFixture(t)
	git(t, fixture.root, "branch", "--unset-upstream", "main")
	fixture.commitAs(fixture.root, "local\n", "local")
	before := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main"))

	err := fixture.controller.Push(context.Background(), app.PushOptions{})
	if !errors.Is(err, app.ErrUpstreamNotConfigured) {
		t.Fatalf("Push error = %v, want ErrUpstreamNotConfigured", err)
	}
	if !strings.Contains(err.Error(), "choose a remote and branch") || !strings.Contains(err.Error(), "set the upstream") {
		t.Fatalf("upstream guidance = %q", err)
	}
	if got := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main")); got != before {
		t.Fatalf("remote moved from %s to %s", before, got)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || state.Notification.Summary != "Push needs an upstream" {
		t.Fatalf("upstream notification = %+v", state.Notification)
	}
	if !strings.Contains(state.Notification.Detail, "origin") || !strings.Contains(state.Notification.Detail, "main") {
		t.Fatalf("notification guidance = %q", state.Notification.Detail)
	}
	if state.RemoteOperation != nil {
		t.Fatalf("operation started = %+v", state.RemoteOperation)
	}
}

func TestPushCanExplicitlyPublishAndSetUpstream(t *testing.T) {
	fixture := newRemoteFixture(t)
	git(t, fixture.root, "branch", "--unset-upstream", "main")
	fixture.commitAs(fixture.root, "local\n", "local")
	want := strings.TrimSpace(git(t, fixture.root, "rev-parse", "HEAD"))

	options := app.PushOptions{Remote: "origin", Branch: "main", SetUpstream: true}
	if err := fixture.controller.Push(context.Background(), options); err != nil {
		t.Fatalf("Push with upstream: %v", err)
	}
	if got := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main")); got != want {
		t.Fatalf("remote main = %s, want %s", got, want)
	}
	if got := strings.TrimSpace(git(t, fixture.root, "rev-parse", "--abbrev-ref", "@{upstream}")); got != "origin/main" {
		t.Fatalf("upstream = %s", got)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Pushed main to origin" {
		t.Fatalf("publish notification = %+v", state.Notification)
	}
}

func TestForceWithLeaseDoesNotOverwriteUnknownRemoteCommit(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	fixture.commit("remote\n", "remote")
	git(t, fixture.seed, "push", "origin", "main")
	remoteHead := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main"))

	err := fixture.controller.Push(context.Background(), app.PushOptions{ForceWithLease: true})
	if err == nil {
		t.Fatal("force-with-lease overwrote an unknown remote commit")
	}
	if got := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main")); got != remoteHead {
		t.Fatalf("remote moved from %s to %s", remoteHead, got)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success {
		t.Fatalf("lease notification = %+v", state.Notification)
	}
	if !strings.Contains(state.Notification.Detail, "stale info") || !strings.Contains(state.Notification.Detail, "failed to push some refs") {
		t.Fatalf("lease diagnostics = %q", state.Notification.Detail)
	}
}

func TestExplicitForceWithLeasePushesAfterFetchRefreshesLease(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	localHead := strings.TrimSpace(git(t, fixture.root, "rev-parse", "HEAD"))
	fixture.commit("remote\n", "remote")
	git(t, fixture.seed, "push", "origin", "main")
	if err := fixture.controller.Fetch(context.Background(), "origin"); err != nil {
		t.Fatal(err)
	}

	if err := fixture.controller.Push(context.Background(), app.PushOptions{ForceWithLease: true}); err != nil {
		t.Fatalf("ForceWithLease: %v", err)
	}
	if got := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main")); got != localHead {
		t.Fatalf("remote main = %s, want %s", got, localHead)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Pushed main to origin" {
		t.Fatalf("force push notification = %+v", state.Notification)
	}
}

func TestPushRejectionKeepsNonFastForwardDiagnostics(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	fixture.commit("remote\n", "remote")
	git(t, fixture.seed, "push", "origin", "main")
	remoteHead := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main"))

	err := fixture.controller.Push(context.Background(), app.PushOptions{})
	if err == nil {
		t.Fatal("non-fast-forward Push succeeded")
	}
	if got := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main")); got != remoteHead {
		t.Fatalf("remote moved from %s to %s", remoteHead, got)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || !strings.Contains(state.Notification.Detail, "Updates were rejected") || !strings.Contains(state.Notification.Detail, "fetch first") {
		t.Fatalf("rejection notification = %+v", state.Notification)
	}
}

func TestPushHookFailureKeepsStdoutAndStderrDiagnostics(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	hook := "#!/bin/sh\nprintf 'hook stdout sentinel\n'\nprintf 'hook stderr sentinel\n' >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(fixture.remote, "hooks", "pre-receive"), []byte(hook), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := fixture.controller.Push(context.Background(), app.PushOptions{}); err == nil {
		t.Fatal("Push succeeded despite rejected hook")
	}
	notification := fixture.controller.Snapshot().Notification
	if notification == nil || notification.Success || !strings.Contains(notification.Detail, "hook stdout sentinel") || !strings.Contains(notification.Detail, "hook stderr sentinel") {
		t.Fatalf("hook failure diagnostics = %+v", notification)
	}
	if got := strings.TrimSpace(git(t, fixture.remote, "log", "-1", "--format=%s", "main")); got != "one" {
		t.Fatalf("rejected hook changed remote subject to %q", got)
	}
}

func TestPushStreamsRemoteProgressAndKeepsDiagnostics(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	release := filepath.Join(filepath.Dir(fixture.remote), "release-hook")
	hook := fmt.Sprintf("#!/bin/sh\nprintf 'hook-started\\n'\nwhile [ ! -f %q ]; do sleep 0.05; done\n", release)
	if err := os.WriteFile(filepath.Join(fixture.remote, "hooks", "pre-receive"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.WriteFile(release, []byte("release"), 0o644)
	result := make(chan error, 1)
	go func() { result <- fixture.controller.Push(context.Background(), app.PushOptions{}) }()

	state := waitForRemoteOperation(t, fixture.controller, func(state app.State) bool {
		return state.RemoteOperation != nil && strings.Contains(state.RemoteOperation.Progress, "hook-started")
	})
	if state.RemoteOperation.Kind != "push" || state.RemoteOperation.Remote != "origin" || !state.RemoteOperation.Running {
		t.Fatalf("progress operation = %+v", state.RemoteOperation)
	}
	if err := os.WriteFile(release, []byte("release"), 0o644); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("Push: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Push did not finish after hook release")
	}
	notification := fixture.controller.SourceControlState().Notification
	if notification == nil || !notification.Success || !strings.Contains(notification.Detail, "remote: hook-started") {
		t.Fatalf("push diagnostics = %+v", notification)
	}
}

func waitForRemoteOperation(t *testing.T, controller *app.Controller, predicate func(app.State) bool) app.State {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		state := controller.SourceControlState()
		if predicate(state) {
			return state
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for remote operation; last operation = %+v", controller.SourceControlState().RemoteOperation)
	return app.State{}
}

func TestCancelRemoteOperationStopsPushAndReportsPartialDiagnostics(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	remoteHead := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main"))
	release := filepath.Join(filepath.Dir(fixture.remote), "release-hook")
	hook := fmt.Sprintf("#!/bin/sh\nprintf 'hook-waiting\\n'\nwhile [ ! -f %q ]; do sleep 0.05; done\n", release)
	if err := os.WriteFile(filepath.Join(fixture.remote, "hooks", "pre-receive"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.WriteFile(release, []byte("release"), 0o644)
	result := make(chan error, 1)
	go func() { result <- fixture.controller.Push(context.Background(), app.PushOptions{}) }()
	waitForRemoteOperation(t, fixture.controller, func(state app.State) bool {
		return state.RemoteOperation != nil && strings.Contains(state.RemoteOperation.Progress, "hook-waiting")
	})

	fixture.controller.CancelRemoteOperation()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled Push error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("canceled Push did not stop")
	}
	if got := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main")); got != remoteHead {
		t.Fatalf("canceled push moved remote from %s to %s", remoteHead, got)
	}
	state := fixture.controller.SourceControlState()
	if state.RemoteOperation != nil {
		t.Fatalf("operation still active = %+v", state.RemoteOperation)
	}
	if state.Notification == nil || state.Notification.Success || state.Notification.Summary != "Push canceled" {
		t.Fatalf("cancel notification = %+v", state.Notification)
	}
	if !strings.Contains(state.Notification.Detail, "hook-waiting") {
		t.Fatalf("partial diagnostics = %q", state.Notification.Detail)
	}
}

func TestRefreshSourceControlPreservesRemoteResultNotification(t *testing.T) {
	fixture := newRemoteFixture(t)
	if err := os.WriteFile(filepath.Join(fixture.root, "note.txt"), []byte("local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, fixture.root, "commit", "-am", "local")
	if err := fixture.controller.Push(context.Background(), app.PushOptions{}); err != nil {
		t.Fatal(err)
	}
	fixture.controller.RefreshSourceControl()
	waitForRemoteOperation(t, fixture.controller, func(state app.State) bool { return !state.Loading })
	notification := fixture.controller.Snapshot().Notification
	if notification == nil || notification.Summary != "Pushed main to origin" || !notification.Success {
		t.Fatalf("status refresh erased remote result: %+v", notification)
	}
}

func TestRefreshSourceControlNeverFetchesAutomatically(t *testing.T) {
	fixture := newRemoteFixture(t)
	before := strings.TrimSpace(git(t, fixture.root, "rev-parse", "refs/remotes/origin/main"))
	fixture.commit("remote\n", "remote")
	git(t, fixture.seed, "push", "origin", "main")
	remoteHead := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main"))
	if remoteHead == before {
		t.Fatal("test setup did not advance remote")
	}

	fixture.controller.RefreshSourceControl()
	state := waitForSourceControl(t, fixture.controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Remotes) == 1
	})
	if got := strings.TrimSpace(git(t, fixture.root, "rev-parse", "refs/remotes/origin/main")); got != before {
		t.Fatalf("background refresh fetched origin/main from %s to %s", before, got)
	}
	if state.Notification != nil && state.Notification.Success {
		t.Fatalf("background refresh reported remote success = %+v", state.Notification)
	}
	if state.RemoteOperation != nil {
		t.Fatalf("background refresh started operation = %+v", state.RemoteOperation)
	}
}

func TestRenameRemoteRefreshesBranchUpstream(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.controller.RefreshSourceControl()
	waitForSourceControl(t, fixture.controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Branches) > 0
	})

	if err := confirmRemoteChange(t, fixture.controller, app.RemoteChangeRename, "origin", "backup", ""); err != nil {
		t.Fatal(err)
	}
	state := fixture.controller.SourceControlState()
	found := false
	for _, branch := range state.Branches {
		if branch.Current {
			found = true
			if branch.Upstream != "backup/main" {
				t.Fatalf("current branch upstream = %q", branch.Upstream)
			}
		}
	}
	if !found {
		t.Fatalf("current branch missing = %+v", state.Branches)
	}
}

func TestRemoveRemoteRefreshesDeletedUpstream(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.controller.RefreshSourceControl()
	waitForSourceControl(t, fixture.controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Branches) > 0
	})

	if err := confirmRemoteChange(t, fixture.controller, app.RemoteChangeRemove, "origin", "", ""); err != nil {
		t.Fatal(err)
	}
	state := fixture.controller.SourceControlState()
	for _, branch := range state.Branches {
		if branch.Current && branch.Upstream != "" {
			t.Fatalf("deleted upstream remains = %q", branch.Upstream)
		}
	}
}

func TestSyncPullsRemoteChangesAndPushesLocalCommits(t *testing.T) {
	fixture := newRemoteFixture(t)
	writeFile(t, fixture.root, "local.txt", "local\n")
	git(t, fixture.root, "add", "local.txt")
	git(t, fixture.root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "local")
	writeFile(t, fixture.seed, "remote.txt", "remote\n")
	git(t, fixture.seed, "add", "remote.txt")
	git(t, fixture.seed, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "remote")
	git(t, fixture.seed, "push", "origin", "main")

	if err := fixture.controller.Sync(context.Background()); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	for _, name := range []string{"local.txt", "remote.txt"} {
		if _, err := os.Stat(filepath.Join(fixture.root, name)); err != nil {
			t.Fatalf("merged %s: %v", name, err)
		}
	}
	localHead := strings.TrimSpace(git(t, fixture.root, "rev-parse", "HEAD"))
	remoteHead := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main"))
	if remoteHead != localHead {
		t.Fatalf("remote main = %s, local HEAD = %s", remoteHead, localHead)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Synced origin/main" {
		t.Fatalf("sync notification = %+v", state.Notification)
	}
	if state.RemoteOperation != nil || state.Merge.InProgress {
		t.Fatalf("sync left operation=%+v merge=%+v", state.RemoteOperation, state.Merge)
	}
}

func TestRenamedRemoteIsUsedByFetchPullPush(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.controller.RefreshSourceControl()
	waitForSourceControl(t, fixture.controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Branches) > 0
	})
	if err := confirmRemoteChange(t, fixture.controller, app.RemoteChangeRename, "origin", "backup", ""); err != nil {
		t.Fatal(err)
	}
	fixture.commit("two\n", "two")
	git(t, fixture.seed, "push", "origin", "main")
	want := strings.TrimSpace(git(t, fixture.seed, "rev-parse", "HEAD"))

	if err := fixture.controller.Fetch(context.Background(), "backup"); err != nil {
		t.Fatalf("Fetch backup: %v", err)
	}
	if got := strings.TrimSpace(git(t, fixture.root, "rev-parse", "refs/remotes/backup/main")); got != want {
		t.Fatalf("backup/main = %s, want %s", got, want)
	}
	if err := fixture.controller.Pull(context.Background()); err != nil {
		t.Fatalf("Pull: %v", err)
	}
	contents, err := os.ReadFile(filepath.Join(fixture.root, "note.txt"))
	if err != nil || string(contents) != "two\n" {
		t.Fatalf("pulled contents = %q, %v", contents, err)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Pulled backup/main" {
		t.Fatalf("pull notification = %+v", state.Notification)
	}

	writeFile(t, fixture.root, "local.txt", "local\n")
	git(t, fixture.root, "add", "local.txt")
	git(t, fixture.root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "local")
	if err := fixture.controller.Push(context.Background(), app.PushOptions{}); err != nil {
		t.Fatalf("Push after rename: %v", err)
	}
	localHead := strings.TrimSpace(git(t, fixture.root, "rev-parse", "HEAD"))
	remoteHead := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main"))
	if remoteHead != localHead {
		t.Fatalf("remote main = %s, local HEAD = %s", remoteHead, localHead)
	}
	state = fixture.controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Pushed main to backup" {
		t.Fatalf("push notification = %+v", state.Notification)
	}
}

func TestPushFollowTagsPublishesOnlyReachableAnnotatedTags(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	mainHead := strings.TrimSpace(git(t, fixture.root, "rev-parse", "HEAD"))
	git(t, fixture.root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "tag", "-a", "release", "-m", "release")
	git(t, fixture.root, "tag", "lightweight")
	git(t, fixture.root, "switch", "-c", "side")
	fixture.commitAs(fixture.root, "side\n", "side")
	git(t, fixture.root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "tag", "-a", "side-release", "-m", "side release")
	git(t, fixture.root, "switch", "main")

	if err := fixture.controller.Push(context.Background(), app.PushOptions{FollowTags: true}); err != nil {
		t.Fatalf("Push with follow-tags: %v", err)
	}
	if got := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/heads/main")); got != mainHead {
		t.Fatalf("remote main = %q, want %q", got, mainHead)
	}
	if got := strings.Fields(git(t, fixture.remote, "tag", "--list")); !slices.Equal(got, []string{"release"}) {
		t.Fatalf("remote tags after follow-tags push = %v, want [release]", got)
	}
	if got := strings.TrimSpace(git(t, fixture.remote, "cat-file", "-t", "refs/tags/release")); got != "tag" {
		t.Fatalf("followed tag object type = %q, want tag", got)
	}
	if got := strings.TrimSpace(git(t, fixture.remote, "rev-parse", "refs/tags/release^{}")); got != mainHead {
		t.Fatalf("followed tag target = %q, want %q", got, mainHead)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Pushed main to origin" {
		t.Fatalf("follow-tags notification = %+v", state.Notification)
	}
}

func TestPushWithoutFollowTagsLeavesReachableAnnotatedTagsLocal(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	git(t, fixture.root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "tag", "-a", "release", "-m", "release")

	if err := fixture.controller.Push(context.Background(), app.PushOptions{}); err != nil {
		t.Fatalf("Push: %v", err)
	}
	if got := strings.TrimSpace(git(t, fixture.remote, "tag", "--list")); got != "" {
		t.Fatalf("default push published tags: %q", got)
	}
}
