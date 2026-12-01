package app_test

import (
	"context"
	"path/filepath"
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
