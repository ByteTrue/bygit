package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bygit/internal/app"
)

func TestRefreshProjectReloadsCleanDocumentFromDisk(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("before"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte("external edit"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller.RefreshProject()

	state := waitForExternalChange(t, controller, func(state app.State) bool {
		return state.Document.Text == "external edit"
	})
	if state.Document.Dirty {
		t.Fatal("reloading an unchanged editor marked it dirty")
	}
}

func TestExternalFileChangeAutomaticallyReloadsCleanDocument(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	writeFile(t, root, "note.txt", "before")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte("written by another process"), 0o600); err != nil {
		t.Fatal(err)
	}
	waitForExternalChange(t, controller, func(state app.State) bool {
		return state.Document.Text == "written by another process" && !state.Document.Dirty
	})
}

func TestRefreshProjectPreservesDirtyDocumentAndReportsExternalChange(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("before"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("my unsaved draft"); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte("agent edit"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller.RefreshProject()

	state := waitForExternalChange(t, controller, func(state app.State) bool {
		return state.Document.ExternalChangePending
	})
	if state.Document.Text != "my unsaved draft" || !state.Document.Dirty {
		t.Fatalf("External Change overwrote the local draft: %+v", state.Document)
	}
	if state.ExternalChangeNotification == nil || !strings.Contains(state.ExternalChangeNotification.Summary, "unsaved changes") {
		t.Fatalf("conflict was not explained: %+v", state.ExternalChangeNotification)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "agent edit" {
		t.Fatalf("refresh changed the external file to %q", contents)
	}
	if err := controller.SaveDocument(context.Background()); err != nil {
		t.Fatal(err)
	}
	if controller.Snapshot().Document.ExternalChangePending {
		t.Fatal("explicitly saving the preserved draft left its External Change unresolved")
	}
}

func TestRefreshProjectReloadsRealGitStatus(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	controller.RefreshSourceControl()
	waitForExternalChange(t, controller, func(state app.State) bool {
		return state.IsRepository && !state.Loading && len(state.Changes) == 0
	})

	writeFile(t, root, "note.txt", "external Git edit\n")
	controller.RefreshProject()

	state := waitForExternalChange(t, controller, func(state app.State) bool {
		return !state.Loading && len(state.Changes) == 1
	})
	if state.Changes[0].Path != "note.txt" || state.Changes[0].Area != app.WorkingTree {
		t.Fatalf("refreshed Git changes = %#v", state.Changes)
	}
}

func TestExternalGitChangeAutomaticallyRefreshesSourceControl(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	controller.RefreshSourceControl()
	waitForExternalChange(t, controller, func(state app.State) bool {
		return state.IsRepository && !state.Loading && len(state.Changes) == 0
	})

	writeFile(t, root, "note.txt", "external Git edit\n")
	state := waitForExternalChange(t, controller, func(state app.State) bool {
		return !state.Loading && len(state.Changes) == 1
	})
	if state.Changes[0].Path != "note.txt" || state.Changes[0].Area != app.WorkingTree {
		t.Fatalf("automatically refreshed Git changes = %#v", state.Changes)
	}
}

func TestExternalChangeRefreshesEditableWorkingTreeDiff(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "working")

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	controller.RefreshSourceControl()
	state := waitForExternalChange(t, controller, func(state app.State) bool {
		return !state.Loading && len(state.Changes) == 1
	})
	controller.SelectChange(state.Changes[0])
	waitForExternalChange(t, controller, func(state app.State) bool {
		return state.Document.Area == app.WorkingTree && state.Document.Text == "working" && state.Diff != nil
	})

	writeFile(t, root, "note.txt", "external diff edit")
	controller.RefreshProject()
	state = waitForExternalChange(t, controller, func(state app.State) bool {
		return state.Document.Text == "external diff edit"
	})
	if state.Document.Dirty || state.Diff == nil || state.Diff.CurrentText != "external diff edit" {
		t.Fatalf("editable diff was not refreshed consistently: document=%+v diff=%+v", state.Document, state.Diff)
	}
}

func TestRefreshProjectWaitsForStableWrite(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	writeFile(t, root, "note.txt", "before")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte("partial"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller.RefreshProject()
	time.Sleep(20 * time.Millisecond)
	if got := controller.Snapshot().Document.Text; got != "before" {
		t.Fatalf("transient partial write was published as stable: %q", got)
	}

	if err := os.WriteFile(path, []byte("complete external edit"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller.RefreshProject()
	waitForExternalChange(t, controller, func(state app.State) bool {
		return state.Document.Text == "complete external edit"
	})
}

type silentProjectWatcher struct {
	events chan struct{}
	errors chan error
}

func (w *silentProjectWatcher) Events() <-chan struct{} { return w.events }
func (w *silentProjectWatcher) Errors() <-chan error    { return w.errors }
func (w *silentProjectWatcher) Close() error            { return nil }

func TestRefreshProjectCoalescesSuccessiveExternalWrites(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "note.txt", "before")
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(),
		WatcherFactory: func(string) (app.ProjectWatcher, error) {
			return &silentProjectWatcher{events: make(chan struct{}), errors: make(chan error)}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}

	writeFile(t, root, "note.txt", "partial one")
	controller.RefreshProject()
	time.Sleep(50 * time.Millisecond)
	writeFile(t, root, "note.txt", "partial two")
	controller.RefreshProject()
	time.Sleep(20 * time.Millisecond)
	if got := controller.Snapshot().Document.Text; got != "before" {
		t.Fatalf("superseded refresh published %q during a write sequence", got)
	}
	writeFile(t, root, "note.txt", "stable final")
	waitForExternalChange(t, controller, func(state app.State) bool {
		return state.Document.Text == "stable final"
	})
}

func TestWatcherFailureKeepsManualRefreshAvailable(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	writeFile(t, root, "note.txt", "before")
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(),
		WatcherFactory: func(string) (app.ProjectWatcher, error) {
			return nil, errors.New("watching denied")
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatalf("watcher failure must not prevent opening the Project: %v", err)
	}
	state := controller.Snapshot()
	if state.Watching || state.ExternalChangeNotification == nil ||
		!strings.Contains(state.ExternalChangeNotification.Summary, "Refresh") {
		t.Fatalf("watcher failure was not actionable: %+v", state)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte("manual refresh"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller.RefreshProject()
	state = waitForExternalChange(t, controller, func(state app.State) bool {
		return state.Document.Text == "manual refresh"
	})
	if state.ExternalChangeNotification == nil || !strings.Contains(state.ExternalChangeNotification.Summary, "Refresh") {
		t.Fatalf("manual refresh hid the watcher failure: %+v", state.ExternalChangeNotification)
	}
}

func TestWatcherRuntimeErrorKeepsManualRefreshAvailable(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "note.txt", "before")
	watcher := &silentProjectWatcher{events: make(chan struct{}), errors: make(chan error, 1)}
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(),
		WatcherFactory: func(string) (app.ProjectWatcher, error) {
			return watcher, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	watcher.errors <- errors.New("directory monitor disconnected")
	state := waitForExternalChange(t, controller, func(state app.State) bool {
		return !state.Watching && state.ExternalChangeNotification != nil
	})
	if !strings.Contains(state.ExternalChangeNotification.Summary, "Refresh") {
		t.Fatalf("runtime watcher error was not actionable: %+v", state.ExternalChangeNotification)
	}

	writeFile(t, root, "note.txt", "after manual refresh")
	controller.RefreshProject()
	waitForExternalChange(t, controller, func(state app.State) bool {
		return state.Document.Text == "after manual refresh"
	})
}

func TestBackgroundSourceControlRefreshKeepsOperationNotification(t *testing.T) {
	setup := func(t *testing.T) (*app.Controller, string) {
		t.Helper()
		root := t.TempDir()
		git(t, root, "init")
		git(t, root, "config", "user.name", "bygit tests")
		git(t, root, "config", "user.email", "tests@example.invalid")
		writeFile(t, root, "note.txt", "base\n")
		git(t, root, "add", "note.txt")
		git(t, root, "commit", "-m", "base")
		controller := app.NewControllerWithStateDir(t.TempDir())
		t.Cleanup(func() { _ = controller.Close() })
		if err := controller.OpenProject(context.Background(), root); err != nil {
			t.Fatal(err)
		}
		return controller, root
	}
	refresh := func(t *testing.T, controller *app.Controller) app.SourceControlState {
		t.Helper()
		controller.RefreshSourceControl()
		return waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
			return !state.Loading
		})
	}

	t.Run("success", func(t *testing.T) {
		controller, root := setup(t)
		writeFile(t, root, "note.txt", "amended\n")
		git(t, root, "add", "note.txt")
		if err := controller.Commit(context.Background(), app.CommitOptions{Message: "amended subject", Amend: true}); err != nil {
			t.Fatalf("Commit --amend: %v", err)
		}
		if notification := controller.SourceControlState().Notification; notification == nil || !notification.Success {
			t.Fatalf("amend notification before refresh = %+v", notification)
		}

		state := refresh(t, controller)
		if state.Notification == nil || state.Notification.Summary != "Commit amended" || !state.Notification.Success {
			t.Fatalf("Source Control refresh erased the amend result: %+v", state.Notification)
		}
	})

	t.Run("failure", func(t *testing.T) {
		controller, root := setup(t)
		writeFile(t, root, "note.txt", "rejected\n")
		git(t, root, "add", "note.txt")
		hook := "#!/bin/sh\nprintf 'hook rejected sentinel\\n'\nexit 23\n"
		if err := os.WriteFile(filepath.Join(root, ".git", "hooks", "pre-commit"), []byte(hook), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := controller.Commit(context.Background(), app.CommitOptions{Message: "must fail"}); err == nil {
			t.Fatal("Commit succeeded despite a failing pre-commit hook")
		}

		state := refresh(t, controller)
		if state.Notification == nil || state.Notification.Success || !strings.Contains(state.Notification.Detail, "hook rejected sentinel") {
			t.Fatalf("Source Control refresh erased the commit diagnostic: %+v", state.Notification)
		}
	})
}

func waitForExternalChange(t *testing.T, controller *app.Controller, predicate func(app.State) bool) app.State {
	t.Helper()
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	for {
		state := controller.Snapshot()
		if predicate(state) {
			return state
		}
		select {
		case <-controller.Updates():
		case <-deadline.C:
			t.Fatalf("timed out waiting for External Change; last state: %#v", state)
		}
	}
}
