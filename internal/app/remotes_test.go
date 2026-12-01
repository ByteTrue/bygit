package app_test

import (
	"context"
	"strings"
	"testing"

	"bygit/internal/app"
)

func confirmRemoteChange(t *testing.T, controller *app.Controller, kind app.RemoteChangeKind, name, newName, url string) error {
	t.Helper()
	change, err := controller.RequestRemoteChange(context.Background(), kind, name, newName, url)
	if err != nil {
		return err
	}
	return controller.ConfirmRemoteChange(context.Background(), change)
}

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

	if err := confirmRemoteChange(t, controller, app.RemoteChangeRemove, "origin", "", ""); err != nil {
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

	if err := confirmRemoteChange(t, controller, app.RemoteChangeSetURL, "origin", "", "../new.git"); err != nil {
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

	if err := confirmRemoteChange(t, controller, app.RemoteChangeRename, "upstream", "backup", ""); err != nil {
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

func TestRemoteValidationRejectsDuplicateNamesAndMalformedURLs(t *testing.T) {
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

	err = controller.AddRemote(context.Background(), "origin", "../other.git")
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("duplicate AddRemote error = %v", err)
	}
	if got := git(t, root, "remote", "get-url", "origin"); got != "../remote.git\n" {
		t.Fatalf("duplicate changed origin URL = %q", got)
	}
	state := controller.SourceControlState()
	if state.Notification == nil || state.Notification.Success || state.Notification.Summary != "Could not add remote origin" {
		t.Fatalf("duplicate notification = %+v", state.Notification)
	}

	err = controller.AddRemote(context.Background(), "broken", "https://")
	if err == nil || !strings.Contains(err.Error(), "host is required") {
		t.Fatalf("malformed URL error = %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "remote")); got != "origin" {
		t.Fatalf("malformed URL added remote = %q", got)
	}

	err = controller.AddRemote(context.Background(), "bad name", "../remote.git")
	if err == nil || !strings.Contains(err.Error(), "not valid") {
		t.Fatalf("invalid name error = %v", err)
	}

	const fakeSecret = "bygit-fake-credential"
	credentialURL := "https://user:" + fakeSecret + "@"
	err = controller.AddRemote(context.Background(), "leaky", credentialURL)
	if err == nil {
		t.Fatal("credential URL without host succeeded")
	}
	if strings.Contains(err.Error(), fakeSecret) || !strings.Contains(err.Error(), "redacted") {
		t.Fatalf("credential error was not redacted = %v", err)
	}
	if strings.Contains(controller.SourceControlState().Notification.Detail, fakeSecret) {
		t.Fatalf("credential notification = %+v", controller.SourceControlState().Notification)
	}

	err = controller.AddRemote(context.Background(), "query", "https://?access_token="+fakeSecret)
	if err == nil || strings.Contains(err.Error(), fakeSecret) || !strings.Contains(err.Error(), "access_token=redacted") {
		t.Fatalf("query credential error = %v", err)
	}
}

func TestDangerousRemoteChangesRequireMatchingConfirmation(t *testing.T) {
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

	err = controller.ConfirmRemoteChange(context.Background(), app.RemoteChange{Kind: app.RemoteChangeRemove, Name: "origin"})
	if err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("unrequested confirmation error = %v", err)
	}
	change, err := controller.RequestRemoteChange(context.Background(), app.RemoteChangeRemove, "origin", "", "")
	if err != nil {
		t.Fatal(err)
	}
	controller.CancelRemoteChange()
	if err := controller.ConfirmRemoteChange(context.Background(), change); err == nil {
		t.Fatal("canceled confirmation was applied")
	}
	if got := strings.TrimSpace(git(t, root, "remote")); got != "origin" {
		t.Fatalf("canceled confirmation changed remotes = %q", got)
	}

	wrong := change
	wrong.Kind = app.RemoteChangeRename
	if _, err := controller.RequestRemoteChange(context.Background(), app.RemoteChangeRemove, "origin", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmRemoteChange(context.Background(), wrong); err == nil {
		t.Fatal("mismatched confirmation was applied")
	}
	controller.CancelRemoteChange()
	if got := strings.TrimSpace(git(t, root, "remote")); got != "origin" {
		t.Fatalf("mismatched confirmation changed remotes = %q", got)
	}

	change, err = controller.RequestRemoteChange(context.Background(), app.RemoteChangeRemove, "origin", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmRemoteChange(context.Background(), change); err != nil {
		t.Fatalf("confirmed remove: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "remote")); got != "" {
		t.Fatalf("confirmed removal retained remotes = %q", got)
	}
}

func TestRemoteCredentialURLsAreRedactedInChangeImpact(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	const fakeSecret = "bygit-fake-credential"
	original := "https://user:" + fakeSecret + "@example.com/repo.git"
	if err := controller.AddRemote(context.Background(), "origin", original); err != nil {
		t.Fatal(err)
	}
	updated := "https://other:" + fakeSecret + "@example.com/new.git"
	change, err := controller.RequestRemoteChange(context.Background(), app.RemoteChangeSetURL, "origin", "", updated)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(change.Impact, fakeSecret) || !strings.Contains(change.Impact, "https://redacted@example.com/new.git") {
		t.Fatalf("change impact leaked credentials = %q", change.Impact)
	}
	if err := controller.ConfirmRemoteChange(context.Background(), change); err != nil {
		t.Fatal(err)
	}
	state := controller.SourceControlState()
	if state.Notification == nil || !strings.Contains(state.Notification.Detail, "https://redacted@example.com/new.git") || strings.Contains(state.Notification.Detail, fakeSecret) {
		t.Fatalf("set-url notification = %+v", state.Notification)
	}
	if got := git(t, root, "remote", "get-url", "origin"); got != updated+"\n" {
		t.Fatalf("configured URL = %q", got)
	}
}
