package desktop

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func newDesktopSubmoduleProject(t *testing.T) (string, string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "protocol.file.allow")
	t.Setenv("GIT_CONFIG_VALUE_0", "always")
	base := t.TempDir()
	submodule := filepath.Join(base, "sub")
	if err := os.Mkdir(submodule, 0o755); err != nil {
		t.Fatal(err)
	}
	runDesktopGit(t, submodule, "init")
	runDesktopGit(t, submodule, "config", "user.name", "bygit tests")
	runDesktopGit(t, submodule, "config", "user.email", "tests@example.invalid")
	if err := os.WriteFile(filepath.Join(submodule, "content.txt"), []byte("submodule\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runDesktopGit(t, submodule, "add", "content.txt")
	runDesktopGit(t, submodule, "commit", "-m", "initial")

	superproject := filepath.Join(base, "super")
	if err := os.Mkdir(superproject, 0o755); err != nil {
		t.Fatal(err)
	}
	runDesktopGit(t, superproject, "init")
	runDesktopGit(t, superproject, "config", "user.name", "bygit tests")
	runDesktopGit(t, superproject, "config", "user.email", "tests@example.invalid")
	if err := os.WriteFile(filepath.Join(superproject, "README.md"), []byte("superproject\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runDesktopGit(t, superproject, "add", "README.md")
	runDesktopGit(t, superproject, "commit", "-m", "initial")
	runDesktopGit(t, superproject, "submodule", "add", submodule, "sub")
	runDesktopGit(t, superproject, "commit", "-m", "add submodule")
	return superproject, submodule
}

func TestSourceControlOpensSubmoduleAsIndependentProjectWindow(t *testing.T) {
	superproject, _ := newDesktopSubmoduleProject(t)
	if err := os.WriteFile(filepath.Join(superproject, "sub", "content.txt"), []byte("dirty\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), superproject); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	opened := ""
	shell.SetProjectWindowOpener(func(root string) { opened = root })

	tt := ui.NewTester(shell.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	state := waitDesktopState(t, controller, func(state app.State) bool {
		return !state.Loading && len(state.Submodules) == 1 && state.Submodules[0].State == app.SubmoduleModified
	})
	tt.Frame()
	if !tt.HasText("Submodule: Modified") {
		t.Fatalf("Source Control lacks submodule status: %v", tt.Texts())
	}
	for _, change := range state.Changes {
		if change.Path != "sub" {
			t.Errorf("parent Source Control aggregated %q from the submodule", change.Path)
		}
	}
	if err := tt.Click("Open as Project"); err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(filepath.Join(superproject, "sub"))
	if err != nil {
		t.Fatal(err)
	}
	if opened != want {
		t.Fatalf("opened submodule Project = %q, want %q", opened, want)
	}
	if root := controller.Snapshot().Project.Root; root != superproject {
		t.Fatalf("parent Project root = %q, want %q", root, superproject)
	}
}

func TestSourceControlShowsSubmoduleRepairHint(t *testing.T) {
	superproject, _ := newDesktopSubmoduleProject(t)
	runDesktopGit(t, superproject, "submodule", "deinit", "-f", "--", "sub")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), superproject); err != nil {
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
	waitDesktopState(t, controller, func(state app.State) bool {
		return !state.Loading && len(state.Submodules) == 1 && state.Submodules[0].State == app.SubmoduleUninitialized
	})
	tt.Frame()
	if !tt.HasText("Submodule: Not initialized") {
		t.Fatalf("Source Control lacks uninitialized status: %v", tt.Texts())
	}
	if !tt.HasText("git submodule update --init") {
		t.Fatalf("Source Control lacks the repair hint: %v", tt.Texts())
	}
	if tt.HasText("Open as Project") {
		t.Fatalf("uninitialized submodule offers an unusable Project action: %v", tt.Texts())
	}
}

func TestCloneFromWelcomeIncludesSubmodulesByDefault(t *testing.T) {
	source, _ := newDesktopSubmoduleProject(t)
	destination := filepath.Join(t.TempDir(), "clone")
	controller := app.NewController()
	defer controller.Close()
	shell := newShell(controller)
	updates := queueNativeUpdates(shell)
	shell.cloneSource = source
	shell.cloneDestination = destination

	tt := ui.NewTester(shell.view, 1200, 800)
	tt.Frame()
	if !tt.HasText("Include submodules") {
		t.Fatalf("welcome screen lacks the submodule clone option: %v", tt.Texts())
	}
	if err := tt.Click("Clone and Open"); err != nil {
		t.Fatal(err)
	}
	dispatchNextNativeUpdate(t, updates)
	contents, err := os.ReadFile(filepath.Join(destination, "sub", "content.txt"))
	if err != nil {
		t.Fatalf("read recursively cloned submodule: %v", err)
	}
	if string(contents) != "submodule\n" {
		t.Fatalf("cloned submodule content = %q, want %q", contents, "submodule\n")
	}
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(state app.State) bool {
		return !state.Loading && len(state.Submodules) == 1 && state.Submodules[0].State == app.SubmoduleClean
	})
}
