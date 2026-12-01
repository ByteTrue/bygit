package app_test

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bygit/internal/app"
)

func TestTagLifecycleUsesRealRefsAndNeverDeletesRemoteTags(t *testing.T) {
	parent := t.TempDir()
	remote := filepath.Join(parent, "remote.git")
	root := filepath.Join(parent, "work")
	git(t, parent, "init", "--bare", remote)
	git(t, parent, "clone", remote, root)
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "push", "-u", "origin", "HEAD")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	head := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))

	if err := controller.CreateTag(context.Background(), "v1.0.0", "", ""); err != nil {
		t.Fatalf("create lightweight tag: %v", err)
	}
	if err := controller.CreateTag(context.Background(), "v1.1.0", head, "Release candidate\n\nDetails"); err != nil {
		t.Fatalf("create annotated tag: %v", err)
	}
	if err := controller.CreateTag(context.Background(), "v1.0.0", head, "must not replace"); err == nil {
		t.Fatal("duplicate tag unexpectedly replaced a ref")
	}
	if notification := controller.Snapshot().Notification; notification == nil || notification.Success || !strings.Contains(notification.Summary, "v1.0.0") || strings.TrimSpace(notification.Detail) == "" {
		t.Fatalf("duplicate tag diagnostic = %+v", notification)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "v1.0.0")); got != head {
		t.Fatalf("duplicate create changed tag target to %q", got)
	}
	if err := controller.ListTags(context.Background()); err != nil {
		t.Fatal(err)
	}
	tags := controller.Snapshot().Tags
	if len(tags) != 2 {
		t.Fatalf("tags = %+v", tags)
	}
	var lightweight, annotated *app.Tag
	for i := range tags {
		switch tags[i].Name {
		case "v1.0.0":
			lightweight = &tags[i]
		case "v1.1.0":
			annotated = &tags[i]
		}
	}
	if lightweight == nil || lightweight.Annotated || lightweight.TargetCommit != head {
		t.Errorf("lightweight tag = %+v", lightweight)
	}
	if annotated == nil || !annotated.Annotated || annotated.TargetCommit != head || annotated.Subject != "Release candidate" || annotated.TaggerName != "bygit tests" {
		t.Errorf("annotated tag = %+v", annotated)
	}
	if err := controller.ShowFileHistory(context.Background(), "unrelated.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenTag(context.Background(), "v1.1.0"); err != nil {
		t.Fatalf("open tag diff: %v", err)
	}
	if diff := controller.Snapshot().CommitDiff; diff == nil || diff.Commit != head || len(diff.Files) != 1 || diff.Files[0].Path != "note.txt" {
		t.Fatalf("tag commit diff = %+v", diff)
	}

	cancel, err := controller.RequestDeleteLocalTag("v1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	controller.CancelDeleteLocalTag()
	if err := controller.ConfirmDeleteLocalTag(context.Background(), cancel); err == nil {
		t.Fatal("canceled tag deletion was accepted")
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "v1.1.0")); got == "" {
		t.Fatal("canceled deletion removed the local tag")
	}
	git(t, root, "push", "origin", "refs/tags/v1.1.0")
	confirmed, err := controller.RequestDeleteLocalTag("v1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDeleteLocalTag(context.Background(), confirmed); err != nil {
		t.Fatalf("confirmed local delete: %v", err)
	}
	if err := controller.ListTags(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := git(t, remote, "rev-parse", "refs/tags/v1.1.0^{}"); strings.TrimSpace(got) != head {
		t.Fatalf("local tag deletion changed remote target: %q", got)
	}
	for _, tag := range controller.Snapshot().Tags {
		if tag.Name == "v1.1.0" {
			t.Fatalf("deleted local tag remains: %+v", controller.Snapshot().Tags)
		}
	}
	if err := controller.ListTags(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestRemoteTagOperationsAreExplicitAndConfirmed(t *testing.T) {
	parent := t.TempDir()
	remote := filepath.Join(parent, "remote.git")
	root := filepath.Join(parent, "work")
	git(t, parent, "init", "--bare", remote)
	git(t, parent, "clone", remote, root)
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.CreateTag(context.Background(), "v1.0.0", "", "Release"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(git(t, remote, "tag", "--list")); got != "" {
		t.Fatalf("local create implicitly pushed tags: %q", got)
	}
	if err := controller.PushTag(context.Background(), "missing", "v1.0.0"); err == nil {
		t.Fatal("push to a missing remote unexpectedly succeeded")
	}
	if notification := controller.Snapshot().Notification; notification == nil || !strings.Contains(notification.Summary, "missing") || notification.Detail == "" {
		t.Fatalf("remote failure diagnostic = %+v", notification)
	}
	if err := controller.PushTag(context.Background(), "origin", "v1.0.0"); err != nil {
		t.Fatalf("explicit tag push: %v", err)
	}
	controller.RefreshSourceControl()
	refreshed := waitForSourceControl(t, controller, func(state app.SourceControlState) bool { return !state.Loading })
	if refreshed.Notification == nil || !refreshed.Notification.Success || refreshed.Notification.Summary != "Pushed tag v1.0.0 to origin" {
		t.Fatalf("Source Control refresh erased the tag push result: %+v", refreshed.Notification)
	}
	head := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	if got := strings.TrimSpace(git(t, remote, "rev-parse", "refs/tags/v1.0.0^{}")); got != head {
		t.Fatalf("pushed tag target = %q, want %q", got, head)
	}
	confirmation, err := controller.RequestDeleteRemoteTag("origin", "v1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	controller.CancelDeleteRemoteTag()
	if err := controller.ConfirmDeleteRemoteTag(context.Background(), confirmation); err == nil {
		t.Fatal("canceled remote deletion was accepted")
	}
	git(t, remote, "rev-parse", "--verify", "refs/tags/v1.0.0")
	confirmation, err = controller.RequestDeleteRemoteTag("origin", "v1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDeleteRemoteTag(context.Background(), confirmation); err != nil {
		t.Fatalf("confirmed remote deletion: %v", err)
	}
	if got := strings.TrimSpace(git(t, remote, "tag", "--list")); got != "" {
		t.Fatalf("remote tag was not deleted: %q", got)
	}
	git(t, root, "rev-parse", "--verify", "refs/tags/v1.0.0")
}

func TestInvalidTagReferencesAreDiagnosed(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	for _, name := range []string{"bad..name", "bad name", ""} {
		if err := controller.CreateTag(context.Background(), name, "", ""); err == nil {
			t.Fatalf("invalid tag name %q was accepted", name)
		}
		notification := controller.Snapshot().Notification
		if notification == nil || notification.Success || strings.TrimSpace(notification.Detail) == "" {
			t.Fatalf("invalid tag name %q diagnostic = %+v", name, notification)
		}
	}
	if err := controller.PushTag(context.Background(), "origin", "bad..name"); err == nil {
		t.Fatal("invalid tag name was pushed")
	}
	notification := controller.Snapshot().Notification
	if notification == nil || notification.Success || strings.TrimSpace(notification.Detail) == "" {
		t.Fatalf("invalid tag push diagnostic = %+v", notification)
	}
}

func TestPushAllTagsPushesEveryLocalTagAndKeepsResultThroughRefresh(t *testing.T) {
	parent := t.TempDir()
	remote := filepath.Join(parent, "remote.git")
	root := filepath.Join(parent, "work")
	git(t, parent, "init", "--bare", remote)
	git(t, parent, "clone", remote, root)
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "push", "-u", "origin", "HEAD")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	head := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	if err := controller.CreateTag(context.Background(), "v1.0.0", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := controller.CreateTag(context.Background(), "v2.0.0", head, "Release"); err != nil {
		t.Fatal(err)
	}

	confirmation, err := controller.RequestPushAllTags(context.Background(), "origin")
	if err != nil {
		t.Fatalf("request all-tags push: %v", err)
	}
	if confirmation.Remote != "origin" || !slices.Equal(confirmation.Tags, []string{"v1.0.0", "v2.0.0"}) {
		t.Fatalf("push-all scope = %+v", confirmation)
	}
	for _, want := range []string{"origin", "v1.0.0", "v2.0.0", "Cancel"} {
		if !strings.Contains(confirmation.Impact, want) {
			t.Fatalf("impact %q does not mention %q", confirmation.Impact, want)
		}
	}
	tampered := confirmation
	tampered.Remote = "elsewhere"
	if err := controller.ConfirmPushAllTags(context.Background(), tampered); err == nil {
		t.Fatal("tampered push-all confirmation was accepted")
	}
	controller.CancelPushAllTags()
	if err := controller.ConfirmPushAllTags(context.Background(), confirmation); err == nil {
		t.Fatal("canceled push-all confirmation was accepted")
	}
	if got := strings.TrimSpace(git(t, remote, "tag", "--list")); got != "" {
		t.Fatalf("canceled push-all published tags: %q", got)
	}

	confirmation, err = controller.RequestPushAllTags(context.Background(), "origin")
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmPushAllTags(context.Background(), confirmation); err != nil {
		t.Fatalf("confirmed all-tags push: %v", err)
	}
	if err := controller.ConfirmPushAllTags(context.Background(), confirmation); err == nil {
		t.Fatal("push-all confirmation was reusable")
	}
	if got := strings.Fields(git(t, remote, "tag", "--list")); !slices.Equal(got, []string{"v1.0.0", "v2.0.0"}) {
		t.Fatalf("remote tags = %v", got)
	}
	if got := strings.TrimSpace(git(t, remote, "cat-file", "-t", "refs/tags/v1.0.0")); got != "commit" {
		t.Fatalf("remote lightweight tag object type = %q", got)
	}
	if got := strings.TrimSpace(git(t, remote, "cat-file", "-t", "refs/tags/v2.0.0")); got != "tag" {
		t.Fatalf("remote annotated tag object type = %q", got)
	}
	if got := strings.TrimSpace(git(t, remote, "rev-parse", "refs/tags/v2.0.0^{}")); got != head {
		t.Fatalf("remote annotated tag target = %q, want %q", got, head)
	}
	git(t, root, "rev-parse", "--verify", "refs/tags/v1.0.0")

	state := controller.SourceControlState()
	if state.Notification == nil || !state.Notification.Success || state.Notification.Summary != "Pushed all tags to origin" || strings.TrimSpace(state.Notification.Detail) == "" {
		t.Fatalf("push-all notification = %+v", state.Notification)
	}
	controller.RefreshSourceControl()
	refreshed := waitForSourceControl(t, controller, func(state app.SourceControlState) bool { return !state.Loading })
	if refreshed.Notification == nil || !refreshed.Notification.Success || refreshed.Notification.Summary != "Pushed all tags to origin" {
		t.Fatalf("Source Control refresh erased the all-tags result: %+v", refreshed.Notification)
	}
}

func TestPushAllTagsReportsNoTagsWithoutContactingRemote(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	confirmation, err := controller.RequestPushAllTags(context.Background(), "origin")
	if !errors.Is(err, app.ErrNoTagsToPush) {
		t.Fatalf("no-tags error = %v, want ErrNoTagsToPush", err)
	}
	if len(confirmation.Tags) != 0 || confirmation.Remote != "" {
		t.Fatalf("no-tags confirmation = %+v", confirmation)
	}
	state := controller.Snapshot()
	if state.Notification == nil || !state.Notification.Success || !strings.Contains(state.Notification.Summary, "No tags to push to origin") {
		t.Fatalf("no-tags notification = %+v", state.Notification)
	}
	if !strings.Contains(strings.ToLower(state.Notification.Detail), "no local tags") {
		t.Fatalf("no-tags detail = %q", state.Notification.Detail)
	}
	if err := controller.ConfirmPushAllTags(context.Background(), confirmation); err == nil {
		t.Fatal("empty confirmation was accepted")
	}
}

func TestPushAllTagsReportsRemoteTagConflictWithoutMovingLocalTag(t *testing.T) {
	parent := t.TempDir()
	remote := filepath.Join(parent, "remote.git")
	root := filepath.Join(parent, "work")
	git(t, parent, "init", "--bare", remote)
	git(t, parent, "clone", remote, root)
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "push", "-u", "origin", "HEAD")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	localTarget := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	if err := controller.CreateTag(context.Background(), "v1.0.0", localTarget, "Release"); err != nil {
		t.Fatal(err)
	}
	if err := controller.PushTag(context.Background(), "origin", "v1.0.0"); err != nil {
		t.Fatal(err)
	}

	writeFile(t, root, "note.txt", "divergent\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "divergent")
	divergent := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "push", "origin", "HEAD")
	git(t, remote, "tag", "--force", "v1.0.0", divergent)

	confirmation, err := controller.RequestPushAllTags(context.Background(), "origin")
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmPushAllTags(context.Background(), confirmation); err == nil {
		t.Fatal("conflicting remote tag was overwritten")
	}
	if got := strings.TrimSpace(git(t, remote, "rev-parse", "refs/tags/v1.0.0^{}")); got != divergent {
		t.Fatalf("failed all-tags push moved remote tag to %q, want %q", got, divergent)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "refs/tags/v1.0.0^{}")); got != localTarget {
		t.Fatalf("failed all-tags push moved local tag to %q, want %q", got, localTarget)
	}
	notification := controller.SourceControlState().Notification
	if notification == nil || notification.Success || notification.Summary != "Could not push tags to origin" {
		t.Fatalf("conflict notification = %+v", notification)
	}
	if !strings.Contains(notification.Detail, "already exists") && !strings.Contains(notification.Detail, "rejected") {
		t.Fatalf("conflict diagnostics = %q", notification.Detail)
	}
}

func TestPushAllTagsTargetsOnlyTheConfirmedRemote(t *testing.T) {
	parent := t.TempDir()
	origin := filepath.Join(parent, "origin.git")
	backup := filepath.Join(parent, "backup.git")
	root := filepath.Join(parent, "work")
	git(t, parent, "init", "--bare", origin)
	git(t, parent, "init", "--bare", backup)
	git(t, parent, "clone", origin, root)
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "push", "-u", "origin", "HEAD")
	git(t, root, "remote", "add", "backup", backup)
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.CreateTag(context.Background(), "v1.0.0", "", ""); err != nil {
		t.Fatal(err)
	}

	confirmation, err := controller.RequestPushAllTags(context.Background(), "backup")
	if err != nil {
		t.Fatal(err)
	}
	if confirmation.Remote != "backup" || !slices.Equal(confirmation.Tags, []string{"v1.0.0"}) {
		t.Fatalf("backup push-all scope = %+v", confirmation)
	}
	if err := controller.ConfirmPushAllTags(context.Background(), confirmation); err != nil {
		t.Fatalf("confirmed backup all-tags push: %v", err)
	}
	if got := strings.TrimSpace(git(t, origin, "tag", "--list")); got != "" {
		t.Fatalf("confirmed backup push wrote origin tags: %q", got)
	}
	if got := strings.TrimSpace(git(t, backup, "tag", "--list")); got != "v1.0.0" {
		t.Fatalf("backup tags = %q, want v1.0.0", got)
	}
	notification := controller.SourceControlState().Notification
	if notification == nil || !notification.Success || notification.Summary != "Pushed all tags to backup" {
		t.Fatalf("backup push notification = %+v", notification)
	}
}

func TestPushAllTagsRejectsScopeChangedAfterRequest(t *testing.T) {
	parent := t.TempDir()
	remote := filepath.Join(parent, "remote.git")
	root := filepath.Join(parent, "work")
	git(t, parent, "init", "--bare", remote)
	git(t, parent, "clone", remote, root)
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "push", "-u", "origin", "HEAD")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.CreateTag(context.Background(), "v1.0.0", "", ""); err != nil {
		t.Fatal(err)
	}
	confirmation, err := controller.RequestPushAllTags(context.Background(), "origin")
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.CreateTag(context.Background(), "v2.0.0", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmPushAllTags(context.Background(), confirmation); err == nil {
		t.Fatal("push-all confirmed after the tag set changed")
	}
	if got := strings.TrimSpace(git(t, remote, "tag", "--list")); got != "" {
		t.Fatalf("scope change still pushed tags: %q", got)
	}
	if got := strings.TrimSpace(git(t, root, "tag", "--list")); got != "v1.0.0\nv2.0.0" {
		t.Fatalf("local tags changed: %q", got)
	}
}

func TestPushAllTagsConfirmationIsClearedOnProjectChange(t *testing.T) {
	parent := t.TempDir()
	remote := filepath.Join(parent, "remote.git")
	rootA := filepath.Join(parent, "work-a")
	rootB := filepath.Join(parent, "work-b")
	git(t, parent, "init", "--bare", remote)
	git(t, parent, "clone", remote, rootA)
	git(t, rootA, "config", "user.name", "bygit tests")
	git(t, rootA, "config", "user.email", "tests@example.invalid")
	writeFile(t, rootA, "note.txt", "base\n")
	git(t, rootA, "add", "note.txt")
	git(t, rootA, "commit", "-m", "base")
	git(t, rootA, "push", "-u", "origin", "HEAD")
	controller, err := app.OpenProject(rootA)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.CreateTag(context.Background(), "v1.0.0", "", ""); err != nil {
		t.Fatal(err)
	}
	confirmation, err := controller.RequestPushAllTags(context.Background(), "origin")
	if err != nil {
		t.Fatalf("request all-tags push: %v", err)
	}
	git(t, parent, "clone", remote, rootB)
	if err := controller.OpenProject(context.Background(), rootB); err != nil {
		t.Fatalf("open cloned project: %v", err)
	}
	err = controller.ConfirmPushAllTags(context.Background(), confirmation)
	if err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("stale all-tags confirmation after project change = %v, want not pending", err)
	}
	if got := strings.TrimSpace(git(t, remote, "tag", "--list")); got != "" {
		t.Fatalf("stale all-tags confirmation published %q", got)
	}
}

func TestPushAllTagsRejectsTagMovedAfterRequest(t *testing.T) {
	parent := t.TempDir()
	remote := filepath.Join(parent, "remote.git")
	root := filepath.Join(parent, "work")
	git(t, parent, "init", "--bare", remote)
	git(t, parent, "clone", remote, root)
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "push", "-u", "origin", "HEAD")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	original := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	if err := controller.CreateTag(context.Background(), "v1.0.0", "", ""); err != nil {
		t.Fatal(err)
	}
	confirmation, err := controller.RequestPushAllTags(context.Background(), "origin")
	if err != nil {
		t.Fatalf("request all-tags push: %v", err)
	}
	writeFile(t, root, "note.txt", "moved\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "moved target")
	moved := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "tag", "--force", "v1.0.0", moved)

	err = controller.ConfirmPushAllTags(context.Background(), confirmation)
	if err == nil {
		t.Fatal("push-all confirmed a tag that was force-moved after the request")
	}
	diagnostic := err.Error()
	if strings.Contains(diagnostic, "no longer pending") || strings.Contains(diagnostic, "local tags changed") {
		t.Fatalf("force-moved tag diagnostic does not identify the moved tag: %q", diagnostic)
	}
	for _, want := range []string{"v1.0.0", original, moved, "now points to"} {
		if !strings.Contains(diagnostic, want) {
			t.Fatalf("force-moved tag diagnostic %q does not mention %q", diagnostic, want)
		}
	}
	if got := strings.TrimSpace(git(t, remote, "tag", "--list")); got != "" {
		t.Fatalf("force-moved tag was still pushed: %q", got)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "refs/tags/v1.0.0")); got != moved {
		t.Fatalf("local tag moved back to %q, want %q", got, moved)
	}

	fresh, err := controller.RequestPushAllTags(context.Background(), "origin")
	if err != nil {
		t.Fatalf("fresh request after rejected push: %v", err)
	}
	if err := controller.ConfirmPushAllTags(context.Background(), fresh); err != nil {
		t.Fatalf("unchanged scope after a fresh request: %v", err)
	}
	if got := strings.TrimSpace(git(t, remote, "rev-parse", "refs/tags/v1.0.0")); got != moved {
		t.Fatalf("remote tag = %q, want the confirmed moved target %q", got, moved)
	}
}

func TestPushAllTagsRejectsRetaggedAnnotatedTagWithSameTarget(t *testing.T) {
	parent := t.TempDir()
	remote := filepath.Join(parent, "remote.git")
	root := filepath.Join(parent, "work")
	git(t, parent, "init", "--bare", remote)
	git(t, parent, "clone", remote, root)
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "push", "-u", "origin", "HEAD")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	target := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	if err := controller.CreateTag(context.Background(), "release", target, "first message"); err != nil {
		t.Fatal(err)
	}
	originalObject := strings.TrimSpace(git(t, root, "rev-parse", "refs/tags/release"))
	confirmation, err := controller.RequestPushAllTags(context.Background(), "origin")
	if err != nil {
		t.Fatalf("request all-tags push: %v", err)
	}
	git(t, root, "tag", "--force", "--annotate", "--message=second message", "release", target)
	retaggedObject := strings.TrimSpace(git(t, root, "rev-parse", "refs/tags/release"))
	if retaggedObject == originalObject {
		t.Fatalf("retagged annotated tag kept object %q", originalObject)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "refs/tags/release^{}")); got != target {
		t.Fatalf("retagged annotated tag peels to %q, want %q", got, target)
	}

	err = controller.ConfirmPushAllTags(context.Background(), confirmation)
	if err == nil {
		t.Fatal("push-all confirmed an annotated tag recreated after the request")
	}
	diagnostic := err.Error()
	for _, want := range []string{"release", originalObject, retaggedObject} {
		if !strings.Contains(diagnostic, want) {
			t.Fatalf("retagged diagnostic %q does not mention %q", diagnostic, want)
		}
	}
	if got := strings.TrimSpace(git(t, remote, "tag", "--list")); got != "" {
		t.Fatalf("recreated annotated tag was still pushed: %q", got)
	}
}

func TestPushAllTagsRejectsTagRenamedAfterRequest(t *testing.T) {
	parent := t.TempDir()
	remote := filepath.Join(parent, "remote.git")
	root := filepath.Join(parent, "work")
	git(t, parent, "init", "--bare", remote)
	git(t, parent, "clone", remote, root)
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "push", "-u", "origin", "HEAD")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	target := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	if err := controller.CreateTag(context.Background(), "v1.0.0", "", ""); err != nil {
		t.Fatal(err)
	}
	confirmation, err := controller.RequestPushAllTags(context.Background(), "origin")
	if err != nil {
		t.Fatalf("request all-tags push: %v", err)
	}
	git(t, root, "tag", "--delete", "v1.0.0")
	git(t, root, "tag", "v1.0.1", target)

	err = controller.ConfirmPushAllTags(context.Background(), confirmation)
	if err == nil || !strings.Contains(err.Error(), "local tags changed") {
		t.Fatalf("renamed tag confirmation = %v, want a scope-change rejection", err)
	}
	if !strings.Contains(err.Error(), "v1.0.0") || !strings.Contains(err.Error(), "v1.0.1") {
		t.Fatalf("rename diagnostic does not list both names: %q", err)
	}
	if got := strings.TrimSpace(git(t, remote, "tag", "--list")); got != "" {
		t.Fatalf("renamed tag was still pushed: %q", got)
	}
}

func TestPushAllTagsImpactDoesNotImplyRemoteTagUpdates(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.CreateTag(context.Background(), "v1.0.0", "", ""); err != nil {
		t.Fatal(err)
	}
	confirmation, err := controller.RequestPushAllTags(context.Background(), "origin")
	if err != nil {
		t.Fatalf("request all-tags push: %v", err)
	}
	impact := confirmation.Impact
	if strings.Contains(strings.ToLower(impact), "updated") {
		t.Fatalf("impact %q implies existing remote tags may be updated", impact)
	}
	for _, want := range []string{"never overwritten", "remote target differs", "push fails"} {
		if !strings.Contains(impact, want) {
			t.Fatalf("impact %q does not state %q", impact, want)
		}
	}
}

func TestPushAllTagsListsTagNamesWhenABranchSharesTheName(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "branch", "v1.0.0")
	git(t, root, "tag", "v1.0.0")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	confirmation, err := controller.RequestPushAllTags(context.Background(), "origin")
	if err != nil {
		t.Fatalf("request all-tags push: %v", err)
	}
	if !slices.Equal(confirmation.Tags, []string{"v1.0.0"}) {
		t.Fatalf("all-tags scope with a same-named branch = %v", confirmation.Tags)
	}
	if strings.Contains(confirmation.Impact, "tags/v1.0.0") {
		t.Fatalf("impact leaked an ambiguous ref name: %q", confirmation.Impact)
	}
}
