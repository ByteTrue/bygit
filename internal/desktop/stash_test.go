package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func TestSourceControlStashLifecycleUsesSharedController(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		desktopGit(t, root, args...)
	}
	if err := os.WriteFile(filepath.Join(root, "tracked.txt"), []byte("before\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", ".")
	desktopGit(t, root, "commit", "-m", "base")
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(),
		WatcherFactory: func(string) (app.ProjectWatcher, error) {
			return nil, fmt.Errorf("watcher unavailable for test")
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if err := os.WriteFile(filepath.Join(root, "tracked.txt"), []byte("after\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "untracked.txt"), []byte("new file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 2 })
	shell.stashMessage = "from UI"
	tt.Frame()
	if err := tt.Click("Include untracked"); err != nil {
		t.Fatalf("untracked scope is missing: %v; texts=%v", err, tt.Texts())
	}
	if err := tt.Click("Stash"); err != nil {
		t.Fatalf("Stash command is missing: %v; texts=%v", err, tt.Texts())
	}
	if got := desktopGit(t, root, "stash", "list"); got == "" {
		t.Fatal("UI did not create a real Git stash")
	}
	if _, err := os.Stat(filepath.Join(root, "untracked.txt")); !os.IsNotExist(err) {
		t.Fatalf("UI scope did not include untracked file: %v", err)
	}
	tt.Frame()
	if err := tt.Click("stash@{0}"); err != nil {
		t.Fatalf("stash list entry is missing: %v; texts=%v", err, tt.Texts())
	}
	waitDesktopState(t, controller, func(s app.State) bool {
		return s.SelectedStash != nil && !s.DiffLoading && s.Diff != nil
	})
	tt.Frame()
	if state := controller.Snapshot(); state.Diff.Path != "tracked.txt" || state.Diff.Editable {
		t.Fatalf("UI stash diff = %+v", state.Diff)
	}
	if err := tt.Click("Apply Stash"); err != nil {
		t.Fatalf("Apply Stash command is missing: %v; texts=%v", err, tt.Texts())
	}
	if got := string(mustDesktopFile(t, filepath.Join(root, "tracked.txt"))); got != "after\n" {
		t.Fatalf("UI apply restored %q", got)
	}
	if len(controller.Snapshot().Stashes) != 1 {
		t.Fatal("UI apply dropped the stash")
	}

	desktopGit(t, root, "reset", "--hard")
	desktopGit(t, root, "clean", "-fd")
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 0 })
	tt.Frame()
	if err := tt.Click("Pop Stash"); err != nil {
		t.Fatalf("Pop Stash command is missing: %v; texts=%v", err, tt.Texts())
	}
	if len(controller.Snapshot().Stashes) != 0 {
		t.Fatal("UI pop kept the successfully restored stash")
	}

	if err := os.Remove(filepath.Join(root, "untracked.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "tracked.txt"), []byte("delete this stash\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 1 })
	shell.stashMessage = "delete me"
	tt.Frame()
	if err := tt.Click("Stash"); err != nil {
		t.Fatal(err)
	}
	if state := controller.Snapshot(); len(state.Stashes) != 1 {
		t.Fatalf("second UI Stash did not create an entry; running=%v message=%q notification=%+v", shell.stashRunning, shell.stashMessage, state.Notification)
	}
	tt.Frame()
	if err := tt.Click("stash@{0}"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool { return s.SelectedStash != nil && s.Diff != nil })
	tt.Frame()
	shell.confirmStashDelete = func(app.StashDeletionConfirmation) (bool, error) { return false, nil }
	tt.Frame()
	if err := tt.Click("Delete Stash"); err != nil {
		t.Fatalf("Delete Stash command is missing: %v; texts=%v", err, tt.Texts())
	}
	if len(controller.Snapshot().Stashes) != 1 {
		t.Fatal("canceling UI deletion dropped the stash")
	}
	shell.confirmStashDelete = func(app.StashDeletionConfirmation) (bool, error) {
		return false, errors.New("dialog failed")
	}
	if err := tt.Click("Delete Stash"); err != nil {
		t.Fatal(err)
	}
	if shell.stashRunning {
		t.Fatal("a failed deletion dialog left stash commands disabled")
	}
	if len(controller.Snapshot().Stashes) != 1 {
		t.Fatal("a deletion dialog error dropped the stash")
	}
	shell.confirmStashDelete = func(app.StashDeletionConfirmation) (bool, error) { return true, nil }
	if err := tt.Click("Delete Stash"); err != nil {
		t.Fatal(err)
	}
	if len(controller.Snapshot().Stashes) != 0 {
		t.Fatal("confirmed UI deletion did not drop the stash")
	}
}

func mustDesktopFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
