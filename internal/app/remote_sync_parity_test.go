package app_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bygit/internal/app"
)

func remoteRef(t *testing.T, root, ref string) string {
	t.Helper()
	cmd := exec.Command("git", "rev-parse", "--verify", "--quiet", ref)
	cmd.Dir = root
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func TestFetchAllUpdatesEveryRemote(t *testing.T) {
	fixture := newRemoteFixture(t)
	backup := filepath.Join(filepath.Dir(fixture.remote), "backup.git")
	git(t, filepath.Dir(fixture.remote), "init", "--bare", backup)
	git(t, fixture.root, "remote", "add", "backup", backup)
	fixture.commit("two\n", "two")
	git(t, fixture.seed, "push", "origin", "main")
	git(t, fixture.seed, "push", backup, "main")
	want := remoteRef(t, fixture.seed, "HEAD")

	if err := fixture.controller.FetchAll(context.Background()); err != nil {
		t.Fatalf("FetchAll: %v", err)
	}
	for _, remote := range []string{"origin", "backup"} {
		if got := remoteRef(t, fixture.root, "refs/remotes/"+remote+"/main"); got != want {
			t.Fatalf("%s/main = %s, want %s", remote, got, want)
		}
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Fetched all remotes" {
		t.Fatalf("fetch all notification = %+v", state.Notification)
	}
	if state.RemoteOperation != nil {
		t.Fatalf("operation still active = %+v", state.RemoteOperation)
	}
}

func TestFetchAllReportsFailingRemoteAndStillFetchesHealthyRemotes(t *testing.T) {
	fixture := newRemoteFixture(t)
	missing := filepath.Join(filepath.Dir(fixture.remote), "missing.git")
	git(t, fixture.root, "remote", "add", "broken", missing)
	fixture.commit("two\n", "two")
	git(t, fixture.seed, "push", "origin", "main")
	want := remoteRef(t, fixture.seed, "HEAD")

	err := fixture.controller.FetchAll(context.Background())
	if err == nil {
		t.Fatal("FetchAll succeeded with a broken remote")
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || state.Notification.Summary != "Could not fetch all remotes" {
		t.Fatalf("fetch all failure notification = %+v", state.Notification)
	}
	if !strings.Contains(state.Notification.Detail, "broken: ") || !strings.Contains(state.Notification.Detail, "does not appear to be a git repository") {
		t.Fatalf("fetch all diagnostics = %q", state.Notification.Detail)
	}
	if got := remoteRef(t, fixture.root, "refs/remotes/origin/main"); got != want {
		t.Fatalf("healthy remote was not fetched: origin/main = %s, want %s", got, want)
	}
}

func TestFetchAllWithoutRemotesIsDiagnosed(t *testing.T) {
	fixture := newRemoteFixture(t)
	git(t, fixture.root, "remote", "remove", "origin")

	if err := fixture.controller.FetchAll(context.Background()); err == nil {
		t.Fatal("FetchAll succeeded without remotes")
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || state.Notification.Summary != "Could not fetch all remotes" {
		t.Fatalf("fetch all notification = %+v", state.Notification)
	}
	if !strings.Contains(state.Notification.Detail, "No remotes") {
		t.Fatalf("fetch all guidance = %q", state.Notification.Detail)
	}
	if state.RemoteOperation != nil {
		t.Fatalf("operation started = %+v", state.RemoteOperation)
	}
}

func TestFetchPruneRemovesDeletedRemoteBranches(t *testing.T) {
	fixture := newRemoteFixture(t)
	git(t, fixture.seed, "branch", "gone")
	git(t, fixture.seed, "push", "origin", "gone")
	if err := fixture.controller.Fetch(context.Background(), "origin"); err != nil {
		t.Fatal(err)
	}
	if got := remoteRef(t, fixture.root, "refs/remotes/origin/gone"); got == "" {
		t.Fatal("prune test setup did not create origin/gone")
	}
	git(t, fixture.seed, "push", "origin", "--delete", "gone")
	if err := fixture.controller.Fetch(context.Background(), "origin"); err != nil {
		t.Fatal(err)
	}
	if got := remoteRef(t, fixture.root, "refs/remotes/origin/gone"); got == "" {
		t.Fatal("plain fetch pruned origin/gone")
	}
	main := remoteRef(t, fixture.root, "refs/remotes/origin/main")

	if err := fixture.controller.FetchPrune(context.Background(), "origin"); err != nil {
		t.Fatalf("FetchPrune: %v", err)
	}
	if got := remoteRef(t, fixture.root, "refs/remotes/origin/gone"); got != "" {
		t.Fatalf("prune left origin/gone at %s", got)
	}
	if got := remoteRef(t, fixture.root, "refs/remotes/origin/main"); got != main {
		t.Fatalf("prune moved origin/main from %s to %s", main, got)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Pruned origin" {
		t.Fatalf("prune notification = %+v", state.Notification)
	}
}

func TestFetchPruneCancelReportsPartialProgress(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commit("two\n", "two")
	git(t, fixture.seed, "push", "origin", "main")
	before := remoteRef(t, fixture.root, "refs/remotes/origin/main")
	release := configureBlockingUploadPack(t, fixture)
	defer release()

	result := make(chan error, 1)
	go func() { result <- fixture.controller.FetchPrune(context.Background(), "origin") }()
	state := waitForRemoteOperation(t, fixture.controller, func(state app.State) bool {
		return state.RemoteOperation != nil && strings.Contains(state.RemoteOperation.Progress, "fetch-waiting")
	})
	if state.RemoteOperation.Kind != "fetch" || state.RemoteOperation.Remote != "origin" {
		t.Fatalf("fetch operation = %+v", state.RemoteOperation)
	}
	fixture.controller.CancelRemoteOperation()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled FetchPrune error = %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("canceled FetchPrune did not stop")
	}
	if got := remoteRef(t, fixture.root, "refs/remotes/origin/main"); got != before {
		t.Fatalf("canceled fetch moved origin/main from %s to %s", before, got)
	}
	state = fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || state.Notification.Summary != "Fetch canceled" {
		t.Fatalf("cancel notification = %+v", state.Notification)
	}
	if !strings.Contains(state.Notification.Detail, "fetch-waiting") {
		t.Fatalf("partial diagnostics = %q", state.Notification.Detail)
	}
}

func TestFetchAllCancelReportsRemainingWork(t *testing.T) {
	fixture := newRemoteFixture(t)
	release := configureBlockingUploadPack(t, fixture)
	defer release()
	result := make(chan error, 1)
	go func() { result <- fixture.controller.FetchAll(context.Background()) }()
	state := waitForRemoteOperation(t, fixture.controller, func(state app.State) bool {
		return state.RemoteOperation != nil && strings.Contains(state.RemoteOperation.Progress, "fetch-waiting")
	})
	if state.RemoteOperation.Kind != "fetch-all" {
		t.Fatalf("fetch all operation = %+v", state.RemoteOperation)
	}
	fixture.controller.CancelRemoteOperation()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled FetchAll error = %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("canceled FetchAll did not stop")
	}
	state = fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || state.Notification.Summary != "Fetch all canceled" {
		t.Fatalf("cancel notification = %+v", state.Notification)
	}
	if !strings.Contains(state.Notification.Detail, "fetch-waiting") {
		t.Fatalf("cancel diagnostics = %q", state.Notification.Detail)
	}
}

func TestRemoteCredentialFailureIsDiagnosedWithoutPrompting(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	fixture := newRemoteFixture(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("WWW-Authenticate", `Basic realm="bygit"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()
	git(t, fixture.root, "remote", "add", "private", strings.Replace(server.URL, "http://", "http://user@", 1)+"/repo.git")
	git(t, fixture.root, "config", "credential.helper", "")

	err := fixture.controller.Fetch(context.Background(), "private")
	if err == nil {
		t.Fatal("credential-protected Fetch succeeded")
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || state.Notification.Summary != "Could not fetch private" {
		t.Fatalf("credential notification = %+v", state.Notification)
	}
	if !strings.Contains(state.Notification.Detail, "terminal prompts disabled") {
		t.Fatalf("credential diagnostics = %q", state.Notification.Detail)
	}
	if _, statErr := os.Stat(filepath.Join(os.Getenv("HOME"), ".git-credentials")); !os.IsNotExist(statErr) {
		t.Fatalf("credential file was written: %v", statErr)
	}
}

func TestPullRebaseReplaysLocalCommitsOnUpstream(t *testing.T) {
	fixture := newRemoteFixture(t)
	writeFile(t, fixture.root, "local.txt", "local\n")
	git(t, fixture.root, "add", "local.txt")
	git(t, fixture.root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "local")
	writeFile(t, fixture.seed, "remote.txt", "remote\n")
	git(t, fixture.seed, "add", "remote.txt")
	git(t, fixture.seed, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "remote")
	git(t, fixture.seed, "push", "origin", "main")
	remoteHead := remoteRef(t, fixture.seed, "HEAD")

	if err := fixture.controller.PullRebase(context.Background()); err != nil {
		t.Fatalf("PullRebase: %v", err)
	}
	if got := remoteRef(t, fixture.root, "HEAD~1"); got != remoteHead {
		t.Fatalf("rebased parent = %s, want upstream %s", got, remoteHead)
	}
	if got := strings.TrimSpace(git(t, fixture.root, "rev-list", "--merges", "--count", "HEAD")); got != "0" {
		t.Fatalf("rebase produced merge commits: %s", got)
	}
	for _, name := range []string{"local.txt", "remote.txt"} {
		if _, err := os.Stat(filepath.Join(fixture.root, name)); err != nil {
			t.Fatalf("rebased worktree missing %s: %v", name, err)
		}
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Rebased origin/main" {
		t.Fatalf("rebase notification = %+v", state.Notification)
	}
	if state.Operation != nil || state.RemoteOperation != nil {
		t.Fatalf("rebase left operation=%+v remote=%+v", state.Operation, state.RemoteOperation)
	}
}

func TestPullRebaseRejectsUnsavedEditorsBeforeContactingRemote(t *testing.T) {
	fixture := newRemoteFixture(t)
	if err := fixture.controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := fixture.controller.EditDocument("unsaved\n"); err != nil {
		t.Fatal(err)
	}
	git(t, fixture.root, "remote", "set-url", "origin", filepath.Join(filepath.Dir(fixture.remote), "missing.git"))

	err := fixture.controller.PullRebase(context.Background())
	if err == nil || !strings.Contains(err.Error(), "save or discard unsaved changes") {
		t.Fatalf("PullRebase error = %v", err)
	}
	state := fixture.controller.SourceControlState()
	if state.Document.Text != "unsaved\n" || !state.Document.Dirty {
		t.Fatalf("unsaved document changed = %+v", state.Document)
	}
	if state.RemoteOperation != nil {
		t.Fatalf("operation started = %+v", state.RemoteOperation)
	}
}

func rebaseConflictFixture(t *testing.T) (remoteFixture, string) {
	t.Helper()
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	localHead := remoteRef(t, fixture.root, "HEAD")
	fixture.commit("remote\n", "remote")
	git(t, fixture.seed, "push", "origin", "main")
	return fixture, localHead
}

func startPullRebaseConflict(t *testing.T, fixture remoteFixture) {
	t.Helper()
	err := fixture.controller.PullRebase(context.Background())
	if err == nil {
		t.Fatal("conflicted PullRebase succeeded")
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || state.Notification.Summary != "Could not pull origin/main" {
		t.Fatalf("conflict notification = %+v", state.Notification)
	}
	if state.Operation == nil || state.Operation.Kind != app.OperationRebase || !strings.Contains(state.Operation.Subject, "local") {
		t.Fatalf("rebase operation = %+v", state.Operation)
	}
	if len(state.Changes) != 1 || state.Changes[0].Path != "note.txt" || state.Changes[0].Status != app.Conflict {
		t.Fatalf("conflict state = %+v", state.Changes)
	}
	if state.RemoteOperation != nil {
		t.Fatalf("operation still active = %+v", state.RemoteOperation)
	}
}

func TestPullRebaseConflictContinuesThroughExistingFlow(t *testing.T) {
	fixture, _ := rebaseConflictFixture(t)
	startPullRebaseConflict(t, fixture)
	writeFile(t, fixture.root, "note.txt", "resolved\n")
	git(t, fixture.root, "add", "note.txt")

	if err := fixture.controller.ContinueRebase(context.Background()); err != nil {
		t.Fatalf("ContinueRebase: %v", err)
	}
	state := fixture.controller.SourceControlState()
	if state.Operation != nil {
		t.Fatalf("rebase still paused = %+v", state.Operation)
	}
	if contents, err := os.ReadFile(filepath.Join(fixture.root, "note.txt")); err != nil || string(contents) != "resolved\n" {
		t.Fatalf("continued contents = %q, %v", contents, err)
	}
	if got := strings.TrimSpace(git(t, fixture.root, "log", "-1", "--format=%s")); got != "local" {
		t.Fatalf("continued subject = %q", got)
	}
}

func TestPullRebaseConflictSkipsThroughExistingFlow(t *testing.T) {
	fixture, _ := rebaseConflictFixture(t)
	startPullRebaseConflict(t, fixture)

	if err := fixture.controller.SkipRebase(context.Background()); err != nil {
		t.Fatalf("SkipRebase: %v", err)
	}
	state := fixture.controller.SourceControlState()
	if state.Operation != nil {
		t.Fatalf("rebase still paused = %+v", state.Operation)
	}
	if got := strings.TrimSpace(git(t, fixture.root, "log", "-1", "--format=%s")); got != "remote" {
		t.Fatalf("skipped subject = %q", got)
	}
}

func TestPullRebaseConflictAbortsThroughExistingFlow(t *testing.T) {
	fixture, localHead := rebaseConflictFixture(t)
	startPullRebaseConflict(t, fixture)

	if err := fixture.controller.AbortRebase(context.Background()); err != nil {
		t.Fatalf("AbortRebase: %v", err)
	}
	state := fixture.controller.SourceControlState()
	if state.Operation != nil {
		t.Fatalf("rebase still paused = %+v", state.Operation)
	}
	if got := remoteRef(t, fixture.root, "HEAD"); got != localHead {
		t.Fatalf("aborted HEAD = %s, want %s", got, localHead)
	}
	if contents, err := os.ReadFile(filepath.Join(fixture.root, "note.txt")); err != nil || string(contents) != "local\n" {
		t.Fatalf("aborted contents = %q, %v", contents, err)
	}
}

func TestSyncRebaseRebasesThenPushes(t *testing.T) {
	fixture := newRemoteFixture(t)
	writeFile(t, fixture.root, "local.txt", "local\n")
	git(t, fixture.root, "add", "local.txt")
	git(t, fixture.root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "local")
	writeFile(t, fixture.seed, "remote.txt", "remote\n")
	git(t, fixture.seed, "add", "remote.txt")
	git(t, fixture.seed, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "remote")
	git(t, fixture.seed, "push", "origin", "main")

	if err := fixture.controller.SyncRebase(context.Background()); err != nil {
		t.Fatalf("SyncRebase: %v", err)
	}
	localHead := remoteRef(t, fixture.root, "HEAD")
	if got := remoteRef(t, fixture.remote, "refs/heads/main"); got != localHead {
		t.Fatalf("remote main = %s, local HEAD = %s", got, localHead)
	}
	if got := strings.TrimSpace(git(t, fixture.root, "rev-list", "--merges", "--count", "HEAD")); got != "0" {
		t.Fatalf("sync rebase produced merge commits: %s", got)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Synced origin/main" {
		t.Fatalf("sync rebase notification = %+v", state.Notification)
	}
}

func TestSyncRebaseConflictStopsBeforePush(t *testing.T) {
	fixture, _ := rebaseConflictFixture(t)
	remoteBefore := remoteRef(t, fixture.remote, "refs/heads/main")

	if err := fixture.controller.SyncRebase(context.Background()); err == nil {
		t.Fatal("conflicted SyncRebase succeeded")
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || state.Notification.Summary != "Could not pull origin/main" {
		t.Fatalf("sync rebase conflict notification = %+v", state.Notification)
	}
	if state.Operation == nil || state.Operation.Kind != app.OperationRebase {
		t.Fatalf("sync rebase operation = %+v", state.Operation)
	}
	if got := remoteRef(t, fixture.remote, "refs/heads/main"); got != remoteBefore {
		t.Fatalf("sync rebase pushed after a pull conflict: remote main = %s, want %s", got, remoteBefore)
	}
}

func TestForcePushRequiresExplicitConfirmationAndOverwritesRemoteHistory(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	localHead := remoteRef(t, fixture.root, "HEAD")
	fixture.commit("remote\n", "remote")
	git(t, fixture.seed, "push", "origin", "main")
	remoteBefore := remoteRef(t, fixture.remote, "refs/heads/main")

	confirmation, err := fixture.controller.RequestForcePush(context.Background(), "", "")
	if err != nil {
		t.Fatalf("RequestForcePush: %v", err)
	}
	if confirmation.Remote != "origin" || confirmation.Branch != "main" {
		t.Fatalf("confirmation destination = %s/%s", confirmation.Remote, confirmation.Branch)
	}
	for _, phrase := range []string{"overwrite remote history", "lease", "Cancel"} {
		if !strings.Contains(confirmation.Impact, phrase) {
			t.Fatalf("confirmation impact = %q, want %q", confirmation.Impact, phrase)
		}
	}
	if got := remoteRef(t, fixture.remote, "refs/heads/main"); got != remoteBefore {
		t.Fatalf("request changed remote from %s to %s", remoteBefore, got)
	}
	if err := fixture.controller.Push(context.Background(), app.PushOptions{}); err == nil {
		t.Fatal("ordinary Push overwrote remote history")
	}
	if got := remoteRef(t, fixture.remote, "refs/heads/main"); got != remoteBefore {
		t.Fatalf("ordinary Push changed remote from %s to %s", remoteBefore, got)
	}

	if err := fixture.controller.ConfirmForcePush(context.Background(), confirmation); err != nil {
		t.Fatalf("ConfirmForcePush: %v", err)
	}
	if got := remoteRef(t, fixture.remote, "refs/heads/main"); got != localHead {
		t.Fatalf("force pushed remote main = %s, want %s", got, localHead)
	}
	if got := strings.TrimSpace(git(t, fixture.remote, "log", "-1", "--format=%s", "main")); got != "local" {
		t.Fatalf("force pushed remote subject = %q", got)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Force pushed main to origin" {
		t.Fatalf("force push notification = %+v", state.Notification)
	}
}

func TestForcePushRejectsStaleOrCanceledConfirmations(t *testing.T) {
	t.Run("canceled", func(t *testing.T) {
		fixture := newRemoteFixture(t)
		fixture.commitAs(fixture.root, "local\n", "local")
		confirmation, err := fixture.controller.RequestForcePush(context.Background(), "", "")
		if err != nil {
			t.Fatal(err)
		}
		fixture.controller.CancelForcePush()
		if err := fixture.controller.ConfirmForcePush(context.Background(), confirmation); err == nil || !strings.Contains(err.Error(), "no longer pending") {
			t.Fatalf("ConfirmForcePush error = %v", err)
		}
	})
	t.Run("superseded", func(t *testing.T) {
		fixture := newRemoteFixture(t)
		fixture.commitAs(fixture.root, "local\n", "local")
		first, err := fixture.controller.RequestForcePush(context.Background(), "", "")
		if err != nil {
			t.Fatal(err)
		}
		second, err := fixture.controller.RequestForcePush(context.Background(), "", "")
		if err != nil {
			t.Fatal(err)
		}
		if err := fixture.controller.ConfirmForcePush(context.Background(), first); err == nil || !strings.Contains(err.Error(), "no longer pending") {
			t.Fatalf("stale ConfirmForcePush error = %v", err)
		}
		if err := fixture.controller.ConfirmForcePush(context.Background(), second); err != nil {
			t.Fatalf("current ConfirmForcePush: %v", err)
		}
	})
	t.Run("tampered", func(t *testing.T) {
		fixture := newRemoteFixture(t)
		fixture.commitAs(fixture.root, "local\n", "local")
		confirmation, err := fixture.controller.RequestForcePush(context.Background(), "", "")
		if err != nil {
			t.Fatal(err)
		}
		confirmation.Remote = "backup"
		if err := fixture.controller.ConfirmForcePush(context.Background(), confirmation); err == nil || !strings.Contains(err.Error(), "no longer pending") {
			t.Fatalf("tampered ConfirmForcePush error = %v", err)
		}
	})
	t.Run("replayed", func(t *testing.T) {
		fixture := newRemoteFixture(t)
		fixture.commitAs(fixture.root, "local\n", "local")
		confirmation, err := fixture.controller.RequestForcePush(context.Background(), "", "")
		if err != nil {
			t.Fatal(err)
		}
		if err := fixture.controller.ConfirmForcePush(context.Background(), confirmation); err != nil {
			t.Fatalf("first ConfirmForcePush: %v", err)
		}
		if err := fixture.controller.ConfirmForcePush(context.Background(), confirmation); err == nil || !strings.Contains(err.Error(), "no longer pending") {
			t.Fatalf("replayed ConfirmForcePush error = %v", err)
		}
	})
	t.Run("upstream changed", func(t *testing.T) {
		fixture := newRemoteFixture(t)
		backup := filepath.Join(filepath.Dir(fixture.remote), "backup.git")
		git(t, filepath.Dir(fixture.remote), "init", "--bare", backup)
		git(t, fixture.root, "remote", "add", "backup", backup)
		git(t, fixture.root, "push", "backup", "main")
		originBefore := remoteRef(t, fixture.remote, "refs/heads/main")
		backupBefore := remoteRef(t, backup, "refs/heads/main")
		fixture.commitAs(fixture.root, "local\n", "local")
		confirmation, err := fixture.controller.RequestForcePush(context.Background(), "", "")
		if err != nil {
			t.Fatal(err)
		}
		git(t, fixture.root, "branch", "--set-upstream-to=backup/main")
		if err := fixture.controller.ConfirmForcePush(context.Background(), confirmation); err == nil || !strings.Contains(err.Error(), "branch or upstream changed since confirmation") {
			t.Fatalf("upstream-changed ConfirmForcePush error = %v", err)
		}
		if got := remoteRef(t, fixture.remote, "refs/heads/main"); got != originBefore {
			t.Fatalf("origin/main changed to %s, want %s", got, originBefore)
		}
		if got := remoteRef(t, backup, "refs/heads/main"); got != backupBefore {
			t.Fatalf("backup/main changed to %s, want %s", got, backupBefore)
		}
	})
}

func TestForcePushWithoutUpstreamReturnsGuidanceWithoutPublishing(t *testing.T) {
	fixture := newRemoteFixture(t)
	git(t, fixture.root, "branch", "--unset-upstream", "main")
	fixture.commitAs(fixture.root, "local\n", "local")
	before := remoteRef(t, fixture.remote, "refs/heads/main")

	_, err := fixture.controller.RequestForcePush(context.Background(), "", "")
	if !errors.Is(err, app.ErrUpstreamNotConfigured) {
		t.Fatalf("RequestForcePush error = %v, want ErrUpstreamNotConfigured", err)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || state.Notification.Summary != "Push needs an upstream" {
		t.Fatalf("upstream notification = %+v", state.Notification)
	}
	if got := remoteRef(t, fixture.remote, "refs/heads/main"); got != before {
		t.Fatalf("remote moved from %s to %s", before, got)
	}
}

func TestForcePushCancelKeepsRemoteAndReportsPartialDiagnostics(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	before := remoteRef(t, fixture.remote, "refs/heads/main")
	release := filepath.Join(filepath.Dir(fixture.remote), "release-hook")
	hook := fmt.Sprintf("#!/bin/sh\nprintf 'hook-waiting\\n'\nwhile [ ! -f %q ]; do sleep 0.05; done\n", release)
	if err := os.WriteFile(filepath.Join(fixture.remote, "hooks", "pre-receive"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.WriteFile(release, []byte("release"), 0o644)
	confirmation, err := fixture.controller.RequestForcePush(context.Background(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() { result <- fixture.controller.ConfirmForcePush(context.Background(), confirmation) }()
	waitForRemoteOperation(t, fixture.controller, func(state app.State) bool {
		return state.RemoteOperation != nil && strings.Contains(state.RemoteOperation.Progress, "hook-waiting")
	})

	fixture.controller.CancelRemoteOperation()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled ConfirmForcePush error = %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("canceled force push did not stop")
	}
	if got := remoteRef(t, fixture.remote, "refs/heads/main"); got != before {
		t.Fatalf("canceled force push moved remote from %s to %s", before, got)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || state.Notification.Summary != "Push canceled" {
		t.Fatalf("cancel notification = %+v", state.Notification)
	}
	if !strings.Contains(state.Notification.Detail, "hook-waiting") {
		t.Fatalf("partial diagnostics = %q", state.Notification.Detail)
	}
}

func TestForcePushHookRejectionKeepsDiagnostics(t *testing.T) {
	fixture := newRemoteFixture(t)
	fixture.commitAs(fixture.root, "local\n", "local")
	before := remoteRef(t, fixture.remote, "refs/heads/main")
	hook := "#!/bin/sh\nprintf 'force hook sentinel\\n' >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(fixture.remote, "hooks", "pre-receive"), []byte(hook), 0o700); err != nil {
		t.Fatal(err)
	}
	confirmation, err := fixture.controller.RequestForcePush(context.Background(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := fixture.controller.ConfirmForcePush(context.Background(), confirmation); err == nil {
		t.Fatal("force push succeeded despite rejected hook")
	}
	if got := remoteRef(t, fixture.remote, "refs/heads/main"); got != before {
		t.Fatalf("rejected force push moved remote from %s to %s", before, got)
	}
	state := fixture.controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || !strings.Contains(state.Notification.Detail, "force hook sentinel") {
		t.Fatalf("force hook diagnostics = %+v", state.Notification)
	}
}

func configureBlockingUploadPack(t *testing.T, fixture remoteFixture) func() {
	t.Helper()
	release := filepath.Join(t.TempDir(), "release")
	script := filepath.Join(t.TempDir(), "upload-pack.sh")
	contents := fmt.Sprintf("#!/bin/sh\nprintf 'fetch-waiting\\n' >&2\nwhile [ ! -f %q ]; do sleep 0.05; done\nexec git-upload-pack \"$@\"\n", release)
	if err := os.WriteFile(script, []byte(contents), 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, fixture.root, "config", "remote.origin.uploadpack", script)
	return func() { _ = os.WriteFile(release, []byte("release"), 0o644) }
}
