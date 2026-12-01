package app_test

import (
	"context"
	"strings"
	"testing"

	"bygit/internal/app"
)

func TestAddRemoteUpdatesRealGitConfigurationAndSourceControlState(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.AddRemote(context.Background(), "origin", "../remote.git"); err != nil {
		t.Fatalf("AddRemote: %v", err)
	}

	if got := git(t, root, "remote", "get-url", "origin"); got != "../remote.git\n" {
		t.Fatalf("origin URL = %q", got)
	}
	state := controller.SourceControlState()
	if len(state.Remotes) != 1 || state.Remotes[0] != (app.Remote{Name: "origin", URL: "../remote.git", PushURL: "../remote.git"}) {
		t.Fatalf("remote state = %+v", state.Remotes)
	}
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Remote origin added" {
		t.Fatalf("add notification = %+v", state.Notification)
	}
}

func TestRemoveRemoteDeletesRealConfigurationAndState(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.AddRemote(context.Background(), "origin", "../remote.git"); err != nil {
		t.Fatal(err)
	}

	if err := controller.RemoveRemote(context.Background(), "origin"); err != nil {
		t.Fatalf("RemoveRemote: %v", err)
	}
	if got := git(t, root, "remote"); got != "" {
		t.Fatalf("remaining remotes = %q", got)
	}
	state := controller.SourceControlState()
	if len(state.Remotes) != 0 {
		t.Fatalf("remote state = %+v", state.Remotes)
	}
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Remote origin removed" {
		t.Fatalf("remove notification = %+v", state.Notification)
	}
}

func TestSetRemoteURLChangesRealConfigurationAndState(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.AddRemote(context.Background(), "origin", "../old.git"); err != nil {
		t.Fatal(err)
	}

	if err := controller.SetRemoteURL(context.Background(), "origin", "../new.git"); err != nil {
		t.Fatalf("SetRemoteURL: %v", err)
	}
	if got := git(t, root, "remote", "get-url", "origin"); got != "../new.git\n" {
		t.Fatalf("origin URL = %q", got)
	}
	state := controller.SourceControlState()
	if len(state.Remotes) != 1 || state.Remotes[0].URL != "../new.git" || state.Remotes[0].PushURL != "../new.git" {
		t.Fatalf("remote state = %+v", state.Remotes)
	}
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Remote origin URL updated" {
		t.Fatalf("set-url notification = %+v", state.Notification)
	}
}

func TestRenameRemoteUpdatesRealConfigurationAndSortedState(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	for name, url := range map[string]string{"upstream": "../upstream.git", "origin": "../origin.git"} {
		if err := controller.AddRemote(context.Background(), name, url); err != nil {
			t.Fatal(err)
		}
	}

	if err := controller.RenameRemote(context.Background(), "upstream", "backup"); err != nil {
		t.Fatalf("RenameRemote: %v", err)
	}
	if got := git(t, root, "remote"); got != "backup\norigin\n" {
		t.Fatalf("remotes = %q", got)
	}
	state := controller.SourceControlState()
	if len(state.Remotes) != 2 || state.Remotes[0].Name != "backup" || state.Remotes[1].Name != "origin" {
		t.Fatalf("remote state = %+v", state.Remotes)
	}
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Remote upstream renamed to backup" {
		t.Fatalf("rename notification = %+v", state.Notification)
	}
}

func TestRefreshSourceControlLoadsExistingRemotes(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "remote", "add", "origin", "../remote.git")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Remotes) == 1
	})
	if state.Remotes[0] != (app.Remote{Name: "origin", URL: "../remote.git", PushURL: "../remote.git"}) {
		t.Fatalf("remote state = %+v", state.Remotes)
	}
}

func TestRemoteCredentialsAreRedactedFromStateAndDiagnostics(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	credentialURL := "https://user:secret@example.com/repo.git"

	if err := controller.AddRemote(context.Background(), "origin", credentialURL); err != nil {
		t.Fatal(err)
	}
	state := controller.SourceControlState()
	if len(state.Remotes) != 1 || strings.Contains(state.Remotes[0].URL, "secret") || strings.Contains(state.Remotes[0].PushURL, "secret") {
		t.Fatalf("remote state leaked credentials = %+v", state.Remotes)
	}
	if state.Notification == nil || strings.Contains(state.Notification.Detail, "secret") || !strings.Contains(state.Notification.Detail, "https://redacted@example.com/repo.git") {
		t.Fatalf("success diagnostics = %+v", state.Notification)
	}

	err = controller.AddRemote(context.Background(), "bad name", credentialURL)
	if err == nil {
		t.Fatal("invalid remote name succeeded")
	}
	if strings.Contains(err.Error(), "secret") || strings.Contains(controller.SourceControlState().Notification.Detail, "secret") {
		t.Fatalf("failure diagnostics leaked credentials = %v / %+v", err, controller.SourceControlState().Notification)
	}
}
