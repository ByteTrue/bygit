package desktop

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestBranchDeletionDialogsUseCancelAsDefault(t *testing.T) {
	check := func(name string, defaultButton, cancelButton int, buttons []string, destructive []int, action string) {
		t.Helper()
		if defaultButton != 0 || cancelButton != 0 {
			t.Fatalf("%s defaults = button %d, cancel %d; want Cancel", name, defaultButton, cancelButton)
		}
		if len(buttons) != 2 || buttons[0] != "Cancel" || buttons[1] != action {
			t.Fatalf("%s buttons = %v; want Cancel/%s", name, buttons, action)
		}
		if len(destructive) != 1 || destructive[0] != 1 {
			t.Fatalf("%s destructive buttons = %v; want [1]", name, destructive)
		}
	}

	merged := branchDeleteDialog(nil, app.Messages{}, app.BranchDeleteConfirmation{Name: "merged", Impact: "merged impact"})
	check("merged branch", merged.DefaultButton, merged.CancelButton, merged.Buttons, merged.DestructiveButtons, "Delete")
	if merged.Title != "Delete branch?" || !strings.Contains(merged.Detail, "merged impact") {
		t.Fatalf("merged dialog = %+v", merged)
	}

	unmerged := branchDeleteDialog(nil, app.Messages{}, app.BranchDeleteConfirmation{Name: "unmerged", Unmerged: true, Impact: "unmerged impact"})
	check("unmerged branch", unmerged.DefaultButton, unmerged.CancelButton, unmerged.Buttons, unmerged.DestructiveButtons, "Force Delete")
	if !strings.Contains(unmerged.Title, "Force delete") || !strings.Contains(unmerged.Message, "Force delete") || !strings.Contains(unmerged.Detail, "unmerged impact") {
		t.Fatalf("unmerged dialog = %+v", unmerged)
	}

	remote := remoteBranchDeleteDialog(nil, app.Messages{}, app.RemoteBranchDeleteConfirmation{Remote: "origin", Name: "feature", Impact: "remote impact"})
	check("remote branch", remote.DefaultButton, remote.CancelButton, remote.Buttons, remote.DestructiveButtons, "Delete")
	if !strings.Contains(remote.Message, "origin/feature") || !strings.Contains(remote.Detail, "remote impact") {
		t.Fatalf("remote dialog = %+v", remote)
	}
}

func TestForcePushDialogsUseCancelAsDefault(t *testing.T) {
	check := func(name string, defaultButton, cancelButton int, buttons []string, destructive []int, action string) {
		t.Helper()
		if defaultButton != 0 || cancelButton != 0 {
			t.Fatalf("%s defaults = button %d, cancel %d; want Cancel", name, defaultButton, cancelButton)
		}
		if len(buttons) != 2 || buttons[0] != "Cancel" || buttons[1] != action {
			t.Fatalf("%s buttons = %v; want Cancel/%s", name, buttons, action)
		}
		if len(destructive) != 1 || destructive[0] != 1 {
			t.Fatalf("%s destructive buttons = %v; want [1]", name, destructive)
		}
	}

	impact := "Force push main to origin and overwrite remote history. Cancel is the safe default."
	plain := forcePushDialog(nil, app.Messages{}, app.ForcePushConfirmation{Remote: "origin", Branch: "main", Impact: impact})
	check("plain force", plain.DefaultButton, plain.CancelButton, plain.Buttons, plain.DestructiveButtons, "Force Push")
	if !strings.Contains(plain.Title, "overwrite remote history") || plain.Message != "Force push main to origin?" || plain.Detail != impact {
		t.Fatalf("plain force dialog = %+v", plain)
	}

	upstream := forcePushDialog(nil, app.Messages{}, app.ForcePushConfirmation{Branch: "main", Impact: impact})
	if !strings.Contains(upstream.Message, "configured upstream") {
		t.Fatalf("upstream force dialog message = %q", upstream.Message)
	}

	lease := forcePushWithLeaseDialog(nil, app.Messages{}, "origin", "main")
	check("lease force", lease.DefaultButton, lease.CancelButton, lease.Buttons, lease.DestructiveButtons, "Force Push with Lease")
	if lease.Message != "Force push main to origin with lease?" || !strings.Contains(lease.Detail, "lease rejects the push") {
		t.Fatalf("lease force dialog = %+v", lease)
	}
}
func TestExplorerEditorAndSaveShareControllerCommands(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if !tt.HasText("Explorer") || !tt.HasText("note.txt") {
		t.Fatalf("Project did not open in Explorer: %v", tt.Texts())
	}

	tt.Click("note.txt")
	if got := controller.Snapshot().Document.Path; got != "note.txt" {
		t.Fatalf("Explorer click selected %q", got)
	}
	tt.Frame()
	tt.ClickAt(500, 150)
	tt.Type("edited ")
	tt.Frame()
	if !controller.Snapshot().Document.Dirty {
		t.Fatalf("typing in the native editor did not reach the controller: buffer=%q document=%+v", shell.editor.Buffer.String(), controller.Snapshot().Document)
	}
	want := shell.editor.Buffer.String()
	if want == "original" {
		t.Fatal("editor text did not change")
	}
	tt.Click("Save")

	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != want {
		t.Fatalf("Save wrote %q, want %q", contents, want)
	}
	if controller.Snapshot().Document.Dirty {
		t.Fatal("Save left the document dirty")
	}
}

func TestExternalChangeReloadsExistingNativeEditor(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	tt.Click("note.txt")
	tt.Frame()
	if got := shell.editor.Buffer.String(); got != "original" {
		t.Fatalf("initial editor = %q", got)
	}

	if err := os.WriteFile(path, []byte("external edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller.RefreshProject()
	waitDesktopState(t, controller, func(state app.State) bool {
		return state.Document.Text == "external edit"
	})
	tt.Frame()
	if got := shell.editor.Buffer.String(); got != "external edit" {
		t.Fatalf("same-path native editor retained %q after External Change", got)
	}
	if shell.editor.Buffer.Modified() {
		t.Fatal("externally reloaded native editor became dirty")
	}
}

func TestExternalChangeWarningPreservesNativeEditor(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	tt.Click("note.txt")
	tt.Frame()
	tt.ClickAt(500, 150)
	tt.Type("local draft ")
	tt.Frame()
	local := shell.editor.Buffer.String()

	if err := os.WriteFile(path, []byte("external edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller.RefreshProject()
	waitDesktopState(t, controller, func(state app.State) bool {
		return state.Document.ExternalChangePending
	})
	tt.Frame()
	if got := shell.editor.Buffer.String(); got != local {
		t.Fatalf("dirty native editor changed from %q to %q", local, got)
	}
	if !tt.HasText("External Change detected; unsaved changes were preserved") {
		t.Fatalf("External Change warning was not visible: %v", tt.Texts())
	}
}

func TestExplorerCreatesFileThroughSharedController(t *testing.T) {
	root := t.TempDir()
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("File operation path"); err != nil {
		t.Fatal(err)
	}
	tt.Type("created.txt")
	if err := tt.Click("New File"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if _, err := os.Stat(filepath.Join(root, "created.txt")); err != nil {
		t.Fatalf("New File did not create disk file: %v", err)
	}
	if !tt.HasText("created.txt") {
		t.Fatalf("created file did not appear in Explorer: %v", tt.Texts())
	}
}

func TestExplorerRenameRetargetsOpenEditor(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "old.txt"), []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if err := tt.Click("old.txt"); err != nil {
		t.Fatal(err)
	}
	shell.pathInput = "renamed.txt"
	tt.Frame()

	if err := tt.Click("Rename"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if _, err := os.Stat(filepath.Join(root, "renamed.txt")); err != nil {
		t.Fatalf("Rename did not rename disk file: %v", err)
	}
	document := controller.Snapshot().Document
	if document.Path != "renamed.txt" || document.Name != "renamed.txt" {
		t.Fatalf("open Document after rename = %+v, want renamed.txt path and name", document)
	}
}

func TestQuickOpenSearchesAndOpensProjectRelativeMatch(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "Guide.md"), []byte("guide"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "other.txt"), []byte("other"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("Quick open"); err != nil {
		t.Fatal(err)
	}
	tt.Type("gui")
	tt.Frame()
	if !tt.HasText("docs/Guide.md") {
		t.Fatalf("Quick open results do not include relative match: %v", tt.Texts())
	}
	if err := tt.Click("docs/Guide.md"); err != nil {
		t.Fatal(err)
	}

	if document := controller.Snapshot().Document; document.Path != "docs/Guide.md" || document.Text != "guide" {
		t.Fatalf("Quick open opened Document %+v", document)
	}
}

func TestExplorerCopyPathUsesSelectedItem(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	platform := &desktopPlatform{}
	controller := newDesktopControllerWithPlatform(t, platform)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.selectedPath = "note.txt"
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("Copy Path"); err != nil {
		t.Fatal(err)
	}

	if want := filepath.Join(root, "note.txt"); platform.copied != want {
		t.Fatalf("copied path = %q, want %q", platform.copied, want)
	}
}

func TestExplorerRevealUsesSelectedItem(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	platform := &desktopPlatform{}
	controller := newDesktopControllerWithPlatform(t, platform)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.selectedPath = "note.txt"
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("Reveal"); err != nil {
		t.Fatal(err)
	}

	if want := filepath.Join(root, "note.txt"); platform.revealed != want {
		t.Fatalf("revealed path = %q, want %q", platform.revealed, want)
	}
}

func newDesktopControllerWithPlatform(t *testing.T, platform app.Platform) *app.Controller {
	t.Helper()
	controller, err := app.NewControllerWithOptions(app.Options{ConfigDir: t.TempDir(), Platform: platform})
	if err != nil {
		t.Fatal(err)
	}
	return controller
}

type desktopPlatform struct {
	copied   string
	revealed string
	openFile string
}

func (p *desktopPlatform) CopyText(_ context.Context, text string) error {
	p.copied = text
	return nil
}

func (p *desktopPlatform) Reveal(_ context.Context, path string) error {
	p.revealed = path
	return nil
}

func (p *desktopPlatform) OpenFile(_ context.Context, path string) error {
	p.openFile = path
	return nil
}

func TestExplorerDeleteRequiresNativeConfirmation(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.selectedPath = "note.txt"
	confirmedPath := ""
	shell.confirmDelete = func(path string) (bool, error) {
		confirmedPath = path
		return false, nil
	}
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}

	if confirmedPath != "note.txt" {
		t.Fatalf("confirmation path = %q, want note.txt", confirmedPath)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("cancelled Delete removed disk file: %v", err)
	}

	shell.confirmDelete = func(string) (bool, error) { return true, nil }
	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("confirmed Delete left file on disk or returned unexpected error: %v", err)
	}
}

func TestExplorerMoveUsesSelectedPathAndDestination(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "archive"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.selectedPath = "note.txt"
	shell.pathInput = "archive/note.txt"
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("Move"); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(root, "archive", "note.txt")); err != nil {
		t.Fatalf("Move did not move disk file: %v", err)
	}
}

func TestExplorerCreatesDirectoryThroughSharedController(t *testing.T) {
	root := t.TempDir()
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.pathInput = "docs"
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("New Folder"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if info, err := os.Stat(filepath.Join(root, "docs")); err != nil || !info.IsDir() {
		t.Fatalf("New Folder info=%v, err=%v", info, err)
	}
}

func TestMarkdownPreviewModesUseTheSharedController(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# Native preview\n\nA rendered paragraph.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.openProject(root)
	shell.openDocument("README.md")
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if controller.MarkdownState().Mode != app.MarkdownSource {
		t.Fatalf("initial Markdown mode = %q, want source", controller.MarkdownState().Mode)
	}
	tt.Click("Preview")
	tt.Frame()
	if controller.MarkdownState().Mode != app.MarkdownPreview || !tt.HasText("Native preview") || !tt.HasText("A rendered paragraph.") {
		t.Fatalf("Preview did not render through the controller: mode=%q texts=%v", controller.MarkdownState().Mode, tt.Texts())
	}
	tt.Click("Split")
	tt.Frame()
	if controller.MarkdownState().Mode != app.MarkdownSplit {
		t.Fatalf("Split mode = %q", controller.MarkdownState().Mode)
	}
	tt.Click("Source")
	tt.Frame()
	if controller.MarkdownState().Mode != app.MarkdownSource {
		t.Fatalf("Source mode = %q", controller.MarkdownState().Mode)
	}
}

func queueNativeUpdates(shell *shell) <-chan func() {
	updates := make(chan func(), 8)
	shell.update = func(fn func()) { updates <- fn }
	return updates
}

func dispatchNextNativeUpdate(t *testing.T, updates <-chan func()) {
	t.Helper()
	select {
	case update := <-updates:
		update()
	case <-time.After(10 * time.Second):
		t.Fatal("background command did not dispatch a native view update")
	}
}

func TestBackgroundCommandsInvalidateTheNativeView(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	shell := newShell(controller)
	updates := queueNativeUpdates(shell)

	shell.openProject(root)
	dispatchNextNativeUpdate(t, updates)
	shell.openDocument("note.txt")
	dispatchNextNativeUpdate(t, updates)
	if got := controller.Snapshot().Document.Path; got != "note.txt" {
		t.Fatalf("background commands opened document %q, want note.txt", got)
	}
}

func TestInitializeProjectFromWelcomeUsesController(t *testing.T) {
	root := t.TempDir()
	controller := app.NewController()
	shell := newShell(controller)
	updates := queueNativeUpdates(shell)
	shell.projectPath = root
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if !tt.HasText("Initialize Git") {
		t.Fatalf("welcome screen has no Initialize Git action: %v", tt.Texts())
	}

	if err := tt.Click("Initialize Git"); err != nil {
		t.Fatal(err)
	}
	dispatchNextNativeUpdate(t, updates)
	if got := controller.Snapshot().Project.Root; got != root {
		t.Fatalf("Initialize Git selected %q, want %q", got, root)
	}
	if _, err := controller.SourceControl(context.Background()); err != nil {
		t.Fatalf("Source Control is unavailable after Initialize Git: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Explorer") {
		t.Fatalf("initialized Project did not show Explorer: %v", tt.Texts())
	}
}

func TestCloneProjectFromWelcomeUsesController(t *testing.T) {
	source := t.TempDir()
	runDesktopGit(t, source, "init")
	destination := filepath.Join(t.TempDir(), "clone")
	controller := app.NewController()
	shell := newShell(controller)
	updates := queueNativeUpdates(shell)
	shell.cloneSource = source
	shell.cloneDestination = destination
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if !tt.HasText("Clone and Open") {
		t.Fatalf("welcome screen has no Clone and Open action: %v", tt.Texts())
	}

	if err := tt.Click("Clone and Open"); err != nil {
		t.Fatal(err)
	}
	dispatchNextNativeUpdate(t, updates)
	project := controller.Snapshot().Project
	if project.Root != destination || project.RepositoryRoot != destination {
		t.Fatalf("Clone and Open Project = %+v, want %q", project, destination)
	}
	if _, err := controller.SourceControl(context.Background()); err != nil {
		t.Fatalf("Source Control is unavailable after Clone and Open: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Explorer") {
		t.Fatalf("cloned Project did not show Explorer: %v", tt.Texts())
	}
}

func TestFirstOpenProjectUsesDirectoryPickerAndShowsExplorer(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.pickProject = func() ([]string, error) { return []string{root}, nil }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if !tt.HasText("Open Project…") {
		t.Fatalf("welcome screen has no Open Project action: %v", tt.Texts())
	}

	if err := tt.Click("Open Project…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := controller.Snapshot().Project.Root; got != root {
		t.Fatalf("Open Project selected %q, want %q", got, root)
	}
	if !tt.HasText("Explorer") || !tt.HasText("note.txt") {
		t.Fatalf("first Project did not show Explorer: %v", tt.Texts())
	}
}

func runDesktopGit(t *testing.T, directory string, args ...string) {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = directory
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

func TestSourceControlShowsRealChangesAndDiffControls(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("old text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "base"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("new text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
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
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 1 })
	tt.Frame()
	if !tt.HasText("Working Tree") || !tt.HasText("note.txt") {
		t.Fatalf("change list missing real Git change: %v", tt.Texts())
	}
	wheelSourceControl(t, tt, "note.txt")
	waitDesktopState(t, controller, func(s app.State) bool { return !s.DiffLoading && s.Diff != nil })
	tt.Frame()
	for _, label := range []string{"Split", "Inline", "Ignore whitespace", "Expand context"} {
		if !tt.HasText(label) {
			t.Fatalf("Diff View lacks %q control: %v", label, tt.Texts())
		}
	}
	wheelSourceControl(t, tt, "Inline")
	tt.Frame()
	if got := controller.Snapshot().Diff.Layout; got != app.Inline {
		t.Fatalf("layout = %v, want Inline", got)
	}
	wheelSourceControl(t, tt, "Stage")
	waitDesktopState(t, controller, func(s app.State) bool {
		return s.Selected != nil && s.Selected.Area == app.Staged && s.Diff != nil && s.Diff.Area == app.Staged && !s.DiffLoading
	})
	if got := desktopGit(t, root, "show", ":note.txt"); got != "new text\n" {
		t.Fatalf("Stage wrote index %q", got)
	}
	tt.Frame()
	wheelSourceControl(t, tt, "Unstage")
	waitDesktopState(t, controller, func(s app.State) bool {
		return s.Selected != nil && s.Selected.Area == app.WorkingTree && s.Diff != nil && s.Diff.Area == app.WorkingTree && !s.DiffLoading
	})
	if got := desktopGit(t, root, "show", ":note.txt"); got != "old text\n" {
		t.Fatalf("Unstage wrote index %q", got)
	}
	if contents, err := os.ReadFile(filepath.Join(root, "note.txt")); err != nil || string(contents) != "new text\n" {
		t.Fatalf("Unstage changed working text %q, %v", contents, err)
	}
}

func TestSourceControlStagesHunkThenAllAndUnstagesAll(t *testing.T) {
	root := t.TempDir()
	runDesktopGit(t, root, "init")
	runDesktopGit(t, root, "config", "user.name", "bygit tests")
	runDesktopGit(t, root, "config", "user.email", "tests@example.invalid")
	var base strings.Builder
	for i := 1; i <= 20; i++ {
		fmt.Fprintf(&base, "line %d\n", i)
	}
	notePath := filepath.Join(root, "note.txt")
	if err := os.WriteFile(notePath, []byte(base.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	runDesktopGit(t, root, "add", ".")
	runDesktopGit(t, root, "commit", "-m", "base")
	modified := strings.Replace(base.String(), "line 1\n", "line 1 changed\n", 1)
	modified = strings.Replace(modified, "line 20\n", "line 20 changed\n", 1)
	if err := os.WriteFile(notePath, []byte(modified), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "new.txt"), []byte("brand new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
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
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 2 })
	tt.Frame()
	wheelSourceControl(t, tt, "note.txt")
	waitDesktopState(t, controller, func(s app.State) bool {
		return !s.DiffLoading && s.Diff != nil && len(s.Diff.Hunks) == 2
	})
	tt.Frame()
	if !tt.HasText("Stage All") || !tt.HasText("Unstage All") || !tt.HasText("Stage Hunk") || !tt.HasText("Stage Lines") {
		t.Fatalf("Source Control lacks hunk or batch controls: %v", tt.Texts())
	}
	shell.diff.GoToHunk(1)
	tt.Frame()
	if hunk, inside := shell.diff.CurrentHunk(); !inside || hunk != 1 {
		t.Fatalf("Diff caret is in hunk %d (inside %v), want hunk 1", hunk, inside)
	}
	wheelSourceControl(t, tt, "Stage Hunk")
	waitDesktopState(t, controller, func(s app.State) bool {
		if s.DiffLoading || s.Diff == nil || s.Selected == nil {
			return false
		}
		return !s.DiffLoading && hasDesktopChange(s.Changes, app.Staged, "note.txt") &&
			hasDesktopChange(s.Changes, app.WorkingTree, "note.txt") && len(s.Diff.Hunks) == 1
	})
	index := desktopGit(t, root, "show", ":note.txt")
	if !strings.Contains(index, "line 20 changed\n") || strings.Contains(index, "line 1 changed\n") {
		t.Fatalf("Stage Hunk wrote index %q", index)
	}
	if !strings.Contains(desktopGit(t, root, "diff", "--cached"), "+line 20 changed") {
		t.Fatal("staged diff does not show only the selected hunk")
	}
	tt.Frame()
	wheelSourceControl(t, tt, "Stage All")
	state := waitDesktopState(t, controller, func(s app.State) bool {
		return !s.Loading && len(s.Changes) == 2 && s.Changes[0].Area == app.Staged && s.Changes[1].Area == app.Staged
	})
	if !hasDesktopChange(state.Changes, app.Staged, "new.txt") {
		t.Fatalf("Stage All did not stage the untracked file: %+v", state.Changes)
	}
	if got := desktopGit(t, root, "show", ":note.txt"); !strings.Contains(got, "line 1 changed\n") {
		t.Fatalf("Stage All index = %q", got)
	}
	if contents, err := os.ReadFile(notePath); err != nil || string(contents) != modified {
		t.Fatalf("Stage All changed working bytes %q, %v", contents, err)
	}
	tt.Frame()
	wheelSourceControl(t, tt, "Unstage All")
	state = waitDesktopState(t, controller, func(s app.State) bool {
		if s.Loading || len(s.Changes) != 2 {
			return false
		}
		for _, change := range s.Changes {
			if change.Area == app.Staged {
				return false
			}
		}
		return true
	})
	if !hasDesktopChange(state.Changes, app.WorkingTree, "note.txt") || !hasDesktopChange(state.Changes, app.Untracked, "new.txt") {
		t.Fatalf("Unstage All groups = %+v", state.Changes)
	}
	if got := desktopGit(t, root, "show", ":note.txt"); got != base.String() {
		t.Fatalf("Unstage All index = %q, want %q", got, base.String())
	}
	if got := desktopGit(t, root, "ls-files", "--", "new.txt"); got != "" {
		t.Fatalf("Unstage All left new.txt in index: %q", got)
	}
	if contents, err := os.ReadFile(notePath); err != nil || string(contents) != modified {
		t.Fatalf("Unstage All changed working bytes %q, %v", contents, err)
	}
}

func TestSourceControlStagesAndUnstagesSelectedLines(t *testing.T) {
	root := t.TempDir()
	runDesktopGit(t, root, "init")
	runDesktopGit(t, root, "config", "user.name", "bygit tests")
	runDesktopGit(t, root, "config", "user.email", "tests@example.invalid")
	base := "one\ntwo\nthree\n"
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte(base), 0o644); err != nil {
		t.Fatal(err)
	}
	runDesktopGit(t, root, "add", ".")
	runDesktopGit(t, root, "commit", "-m", "base")
	if err := os.WriteFile(path, []byte("one\nTWO\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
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
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 1 })
	tt.Frame()
	wheelSourceControl(t, tt, "note.txt")
	waitDesktopState(t, controller, func(s app.State) bool { return !s.DiffLoading && s.Diff != nil })
	tt.Frame()
	shell.diff.SetSelectedLines(editor.DiffLineRange{Side: editor.DiffNew, Start: 1, End: 1}, true)
	tt.Frame()
	wheelSourceControl(t, tt, "Stage Lines")
	waitDesktopState(t, controller, func(s app.State) bool {
		return !s.DiffLoading && s.Selected != nil && s.Selected.Area == app.Staged
	})
	if got := desktopGit(t, root, "show", ":note.txt"); got != "one\nTWO\nthree\n" {
		t.Fatalf("Stage Lines index = %q", got)
	}
	tt.Frame()
	shell.diff.SetSelectedLines(editor.DiffLineRange{Side: editor.DiffNew, Start: 1, End: 1}, true)
	tt.Frame()
	wheelSourceControl(t, tt, "Unstage Lines")
	waitDesktopState(t, controller, func(s app.State) bool {
		return !s.DiffLoading && s.Selected != nil && s.Selected.Area == app.WorkingTree
	})
	if got := desktopGit(t, root, "show", ":note.txt"); got != base {
		t.Fatalf("Unstage Lines index = %q", got)
	}
	if contents, err := os.ReadFile(path); err != nil || string(contents) != "one\nTWO\nthree\n" {
		t.Fatalf("line operations changed working bytes %q, %v", contents, err)
	}
}

func hasDesktopChange(changes []app.Change, area app.ChangeArea, path string) bool {
	for _, change := range changes {
		if change.Area == area && change.Path == path {
			return true
		}
	}
	return false
}

func waitDesktopState(t *testing.T, controller *app.Controller, predicate func(app.State) bool) app.State {
	t.Helper()
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		state := controller.Snapshot()
		if predicate(state) {
			return state
		}
		select {
		case <-controller.Updates():
		case <-ticker.C:
		case <-deadline.C:
			state = controller.Snapshot()
			if predicate(state) {
				return state
			}
			t.Fatalf("timed out waiting for desktop state: %#v; notification=%+v", state, state.Notification)
		}
	}
}
func TestSourceControlDiffEditsAndSavesThroughController(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("old text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "base"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	if err := os.WriteFile(path, []byte("new text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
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
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 1 })
	tt.Frame()
	wheelSourceControl(t, tt, "note.txt")
	waitDesktopState(t, controller, func(s app.State) bool { return !s.DiffLoading && s.Diff != nil })
	tt.Frame()
	if shell.diff == nil || !shell.diff.Editable || shell.diff.New == nil || shell.diff.New.String() != "new text\n" {
		t.Fatalf("native diff is not backed by editable full text: %#v", shell.diff)
	}
	shell.diff.New.Edit(editor.Edit{Start: 0, End: 0, Text: "human "})
	tt.Frame()
	state := controller.Snapshot()
	want := shell.diff.New.String()
	if want == "new text\n" || state.Document.Text != want || !state.Document.Dirty || state.Diff == nil || !state.Diff.Dirty {
		t.Fatalf("native edit did not reach shared controller: buffer=%q document=%+v", want, state.Document)
	}
	if contents, err := os.ReadFile(path); err != nil || string(contents) != "new text\n" {
		t.Fatalf("editing wrote disk before Save: %q, %v", contents, err)
	}
	wheelSourceControl(t, tt, "Save Diff")
	if contents, err := os.ReadFile(path); err != nil || string(contents) != want {
		t.Fatalf("Save Diff wrote %q, want %q, %v", contents, want, err)
	}
}
func desktopGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, output)
	}
	return string(output)
}
func TestSourceControlLongDiffKeepsLayoutScrollAndUnsavedTextPerFile(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		var base strings.Builder
		for line := 1; line <= 240; line++ {
			fmt.Fprintf(&base, "%s line %03d\n", name, line)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(base.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "base"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		path := filepath.Join(root, name)
		contents, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		changed := strings.Replace(string(contents), "line 120", "changed 120", 1)
		if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	controller := app.NewController()
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1600, 900)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 2 })
	tt.Frame()
	selectDiff := func(name string) {
		t.Helper()
		wheelSourceControl(t, tt, name)
		waitDesktopState(t, controller, func(s app.State) bool {
			return s.Diff != nil && s.Diff.Path == name && !s.DiffLoading
		})
		tt.Frame()
	}
	selectDiff("a.txt")
	wheelSourceControl(t, tt, "Expand context")
	waitDesktopState(t, controller, func(s app.State) bool { return s.Diff != nil && s.Diff.ContextLines > 3 && !s.DiffLoading })
	tt.Frame()
	aState := shell.diff
	if got := aState.New.String(); len(got) < 3000 || !strings.Contains(got, "a.txt line 240\n") {
		t.Fatalf("long diff is truncated: %d bytes", len(got))
	}
	aState.SplitPercent = 0.63
	aState.SetScrollY(1200)
	tt.Frame()
	if aState.ScrollY() <= 0 {
		t.Fatal("long diff did not scroll to its hunk")
	}
	wheelSourceControl(t, tt, "Inline")
	tt.Frame()
	if shell.diff != aState || aState.Layout != editor.DiffUnified || aState.SplitPercent != 0.63 {
		t.Fatal("layout changed the per-file diff state")
	}
	selectDiff("b.txt")
	if shell.diff == aState || !strings.Contains(shell.diff.New.String(), "b.txt line 240\n") {
		t.Fatal("second file did not receive independent full diff state")
	}
	selectDiff("a.txt")
	if shell.diff != aState || aState.Layout != editor.DiffUnified || aState.SplitPercent != 0.63 {
		t.Fatal("returning to a file lost its layout state")
	}
	shell.diff.New.Edit(editor.Edit{Text: "precious "})
	tt.Frame()
	if state := controller.Snapshot(); !state.Document.Dirty || !strings.HasPrefix(state.Document.Text, "precious ") {
		t.Fatalf("MyGo edit did not reach controller: %+v", state.Document)
	}
	selectDiff("b.txt")
	selectDiff("a.txt")
	if !strings.HasPrefix(shell.diff.New.String(), "precious ") || !strings.Contains(shell.diff.New.String(), "a.txt line 240\n") {
		t.Fatal("returning to a file lost its unsaved long-diff text")
	}
	contents, err := os.ReadFile(filepath.Join(root, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(string(contents), "precious ") {
		t.Fatal("viewing or switching files wrote an unsaved draft to disk")
	}
}

type desktopTestSystem struct {
	locale string
	dark   bool
}

func (s desktopTestSystem) Locale() string  { return s.locale }
func (s desktopTestSystem) DarkTheme() bool { return s.dark }

func TestSavedTypographyReachesTheNativeEditor(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(),
		System:    desktopTestSystem{locale: "en-US"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := app.Preferences{EditorFontSize: 18, EditorLineHeight: 1.8}
	if err := controller.UpdatePreferences(want); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if shell.editor == nil {
		t.Fatal("document did not create an editor")
	}
	if got := shell.editor.Font.Size; got != 18 {
		t.Fatalf("editor font size = %v, want 18", got)
	}
	if got := shell.editor.LineHeight; got != 1.8 {
		t.Fatalf("editor line height = %v, want 1.8", got)
	}
}

func TestLocalizedPreferencesAndCommandPaletteShareController(t *testing.T) {
	configDir := t.TempDir()
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: configDir,
		System:    desktopTestSystem{locale: "zh-Hans-CN"},
	})
	if err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if !tt.HasText("偏好设置") || !tt.HasText("命令") || !tt.HasText("打开项目…") {
		t.Fatalf("welcome did not follow Simplified Chinese: %v", tt.Texts())
	}
	if err := tt.Click("偏好设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("编辑器排版") {
		t.Fatalf("Preferences did not open localized typography settings: %v", tt.Texts())
	}
	shell.fontSize = "18"
	shell.lineHeight = "1.8"
	if err := tt.Click("存储"); err != nil {
		t.Fatal(err)
	}
	if got := controller.Snapshot().Preferences; got.EditorFontSize != 18 || got.EditorLineHeight != 1.8 {
		t.Fatalf("Preferences Save produced %+v", got)
	}
	reopened, err := app.NewControllerWithOptions(app.Options{ConfigDir: configDir})
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.Snapshot().Preferences; got.EditorFontSize != 18 || got.EditorLineHeight != 1.8 {
		t.Fatalf("Preferences were not persisted: %+v", got)
	}

	if err := tt.Click("命令"); err != nil {
		t.Fatal(err)
	}
	shell.query = "偏好"
	tt.Frame()
	if !tt.HasText("偏好设置") || tt.HasText("退出") {
		t.Fatalf("localized command search returned %v", tt.Texts())
	}
	if err := tt.Click("偏好设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if shell.page != app.OpenPreferences {
		t.Fatalf("executing filtered command opened %q, want Preferences", shell.page)
	}
}

func TestChineseProjectChromeUsesControllerMessages(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(), System: desktopTestSystem{locale: "zh-CN"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if !tt.HasText("资源管理器") || !tt.HasText("存储") || tt.HasText("Explorer") {
		t.Fatalf("Project chrome did not follow Simplified Chinese: %v", tt.Texts())
	}
}

func TestChineseSmokeKeyPanelsAndDestructiveConfirmation(t *testing.T) {
	root := t.TempDir()
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(), System: desktopTestSystem{locale: "zh-Hans-CN"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	for _, text := range []string{"资源管理器", "搜索", "源代码管理", "存储"} {
		if !tt.HasText(text) {
			t.Fatalf("Simplified Chinese chrome is missing %q: %v", text, tt.Texts())
		}
	}
	if err := tt.Click("源代码管理"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, text := range []string{"源代码管理", "工作树", "远程", "正在读取 Git 状态…", "选择要审查的更改"} {
		if !tt.HasText(text) {
			t.Fatalf("Source Control panel is missing %q: %v", text, tt.Texts())
		}
	}
	dialog := branchDeleteDialog(nil, controller.Snapshot().Messages, app.BranchDeleteConfirmation{Name: "feature"})
	if dialog.Title != "删除分支？" || dialog.Message != "删除 feature？" {
		t.Fatalf("destructive dialog = %+v", dialog)
	}
	if len(dialog.Buttons) != 2 || dialog.Buttons[0] != "取消" || dialog.Buttons[1] != "删除" {
		t.Fatalf("destructive dialog buttons = %v", dialog.Buttons)
	}
	if dialog.DefaultButton != 0 || dialog.CancelButton != 0 || len(dialog.DestructiveButtons) != 1 || dialog.DestructiveButtons[0] != 1 {
		t.Fatalf("destructive dialog defaults = %+v", dialog)
	}
}

func TestSimplifiedChineseGitWorkspaceSmoke(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		desktopGit(t, root, args...)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	mainBranch := strings.TrimSpace(desktopGit(t, root, "branch", "--show-current"))
	desktopGit(t, root, "checkout", "-b", "feature")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("feature\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "commit", "-am", "feature work")
	desktopGit(t, root, "checkout", mainBranch)

	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(),
		System:    desktopTestSystem{locale: "zh-Hans-CN"},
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

	var deletion *app.BranchDeleteConfirmation
	confirmations := 0
	shell.confirmBranchDelete = func(confirmation app.BranchDeleteConfirmation) (bool, error) {
		deletion = &confirmation
		confirmations++
		return false, nil
	}

	tt := ui.NewTester(shell.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("源代码管理"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool {
		return s.IsRepository && !s.Loading && s.CurrentBranch == mainBranch && len(s.Changes) == 0
	})
	tt.Frame()
	for _, text := range []string{"源代码管理", "没有更改"} {
		if !tt.HasText(text) {
			t.Fatalf("clean repository panel is missing %q: %v", text, tt.Texts())
		}
	}

	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("staged from Chinese UI\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(s app.State) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.WorkingTree
	})
	tt.Frame()
	wheelSourceControlUnder(t, tt, "工作树", "全部暂存")
	waitDesktopState(t, controller, func(s app.State) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.Staged
	})
	wheelSourceControlUnder(t, tt, "工作树", "提交消息")
	tt.Type("来自 zh 界面")
	wheelSourceControlUnder(t, tt, "工作树", "提交")
	waitDesktopState(t, controller, func(s app.State) bool { return !s.Loading && len(s.Changes) == 0 })
	if got := desktopGit(t, root, "log", "-1", "--format=%s"); got != "来自 zh 界面\n" {
		t.Fatalf("commit from Chinese UI = %q", got)
	}

	tt.Frame()
	wheelSourceControlUnder(t, tt, "工作树", "删除 feature")
	if confirmations != 1 || deletion == nil {
		t.Fatalf("deleting a merged branch asked for confirmation %d times: %+v", confirmations, deletion)
	}
	if !deletion.Unmerged || !strings.Contains(deletion.Impact, "尚未完全合并") {
		t.Fatalf("unmerged branch delete impact is not localized: %+v", deletion)
	}
	dialog := branchDeleteDialog(nil, controller.Snapshot().Messages, *deletion)
	if dialog.Title != "强制删除未合并的分支？" || dialog.Message != "强制删除 feature？" {
		t.Fatalf("branch delete dialog = %+v", dialog)
	}
	if len(dialog.Buttons) != 2 || dialog.Buttons[0] != "取消" || dialog.Buttons[1] != "强制删除" {
		t.Fatalf("branch delete buttons = %v", dialog.Buttons)
	}
	if dialog.DefaultButton != 0 || dialog.CancelButton != 0 || len(dialog.DestructiveButtons) != 1 || dialog.DestructiveButtons[0] != 1 {
		t.Fatalf("branch delete defaults = %+v", dialog)
	}

	if err := tt.Click("命令"); err != nil {
		t.Fatal(err)
	}
	shell.query = "检查更新"
	tt.Frame()
	if !tt.HasText("检查更新…") {
		t.Fatalf("localized command palette has no update command: %v", tt.Texts())
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}

	messages := controller.Snapshot().Messages
	items := menuItems(messages, false, menuActions{})
	file := menuItemByLabel(items, "文件")
	if file == nil {
		t.Fatalf("localized menu has no File menu: %v", tt.Texts())
	}
	for _, label := range []string{"新建窗口", "检查更新…"} {
		if item := menuItemByLabel(file.Submenu, label); item == nil {
			t.Fatalf("localized File menu is missing %q", label)
		}
	}
	if item := menuItemByLabel(file.Submenu, "新建窗口"); item.Accelerator != "Cmd+N" {
		t.Fatalf("New Window accelerator = %q, want Cmd+N", item.Accelerator)
	}
}

func TestNativeTabsSwitchAndDirtyCloseConfirmation(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{"a.txt": "alpha", "b.txt": "beta"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := controller.OpenDocument(context.Background(), name); err != nil {
			t.Fatal(err)
		}
	}
	if err := controller.SelectDocument("a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("alpha draft"); err != nil {
		t.Fatal(err)
	}
	if err := controller.SelectDocument("b.txt"); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if !tt.HasText("a.txt •") || !tt.HasText("b.txt") {
		t.Fatalf("native tabs are missing: %v", tt.Texts())
	}
	if err := tt.Click("a.txt •"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := controller.Snapshot().Document; got.Path != "a.txt" || got.Text != "alpha draft" {
		t.Fatalf("tab click selected %+v", got)
	}

	if err := tt.Click("Close Tab"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Unsaved Changes") || controller.Snapshot().CloseRequest == nil {
		t.Fatalf("dirty Close Tab did not confirm: %v", tt.Texts())
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(controller.Snapshot().Documents) != 2 || !controller.Snapshot().Document.Dirty {
		t.Fatal("Cancel closed the dirty tab")
	}
	if err := tt.Click("Close Tab"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Don't Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(controller.Snapshot().Documents) != 1 || controller.Snapshot().Documents[0].Path != "b.txt" {
		t.Fatalf("Don't Save left tabs %+v", controller.Snapshot().Documents)
	}
	contents, err := os.ReadFile(filepath.Join(root, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "alpha" {
		t.Fatalf("Don't Save wrote original: %q", contents)
	}
}

func TestNativeRecoveryComparisonRestoresWithoutWritingOriginal(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	stateDir := t.TempDir()
	crashed := app.NewControllerWithStateDir(stateDir)
	if err := crashed.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := crashed.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := crashed.EditDocument("recovered draft"); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	for _, text := range []string{"Recovery Available", "Original on Disk", "Recovered Changes", "original", "recovered draft"} {
		if !tt.HasText(text) {
			t.Fatalf("recovery comparison is missing %q: %v", text, tt.Texts())
		}
	}

	if err := tt.Click("Restore to Editor"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	document := controller.Snapshot().Document
	if document.Text != "recovered draft" || !document.Dirty || len(controller.Snapshot().Recoveries) != 0 {
		t.Fatalf("restore did not produce a dirty recovered tab: %+v", document)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "original" {
		t.Fatalf("Restore to Editor wrote original: %q", contents)
	}
}

func TestNativeRecoveryCanBeDiscarded(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	stateDir := t.TempDir()
	crashed := app.NewControllerWithStateDir(stateDir)
	if err := crashed.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := crashed.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := crashed.EditDocument("unwanted draft"); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	if err := tt.Click("Discard Recovery"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	state := controller.Snapshot()
	if len(state.Recoveries) != 0 || state.Document.Text != "original" || state.Document.Dirty {
		t.Fatalf("discard changed the original document or retained recovery: %+v", state)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "original" {
		t.Fatalf("Discard Recovery wrote original: %q", contents)
	}
}

func TestNativeSidebarSelectionUsesPersistentControllerState(t *testing.T) {
	root := t.TempDir()
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if controller.Snapshot().Sidebar != app.SidebarSourceControl || !tt.HasText("Source Control") {
		t.Fatalf("Source Control sidebar was not selected: %+v %v", controller.Snapshot().Sidebar, tt.Texts())
	}
	if err := tt.Click("Explorer"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if controller.Snapshot().Sidebar != app.SidebarExplorer || !tt.HasText("Files") {
		t.Fatalf("Explorer sidebar was not selected: %+v %v", controller.Snapshot().Sidebar, tt.Texts())
	}
}

func TestStashDropAllDialogUsesCancelAsDefault(t *testing.T) {
	confirmation := app.StashDropAllConfirmation{Count: 3, Impact: "Permanently delete all 3 stashes. This cannot be undone."}
	dialog := stashDropAllDialog(nil, app.Messages{}, confirmation)
	if dialog.DefaultButton != 0 || dialog.CancelButton != 0 {
		t.Fatalf("defaults = button %d, cancel %d; want Cancel", dialog.DefaultButton, dialog.CancelButton)
	}
	if len(dialog.Buttons) != 2 || dialog.Buttons[0] != "Cancel" || dialog.Buttons[1] != "Delete All" {
		t.Fatalf("buttons = %v; want Cancel/Delete All", dialog.Buttons)
	}
	if len(dialog.DestructiveButtons) != 1 || dialog.DestructiveButtons[0] != 1 {
		t.Fatalf("destructive buttons = %v; want [1]", dialog.DestructiveButtons)
	}
	if dialog.Title != "Delete all stashes?" || dialog.Message != confirmation.Impact {
		t.Fatalf("dialog = %+v", dialog)
	}
}

func TestMergeFinishDialogUsesCancelAsDefault(t *testing.T) {
	confirmation := app.MergeFinishConfirmation{Head: "abc123", Impact: "Finish the merge and create the merge commit from the staged resolutions."}
	dialog := mergeFinishDialog(nil, app.Messages{}, confirmation)
	if dialog.DefaultButton != 0 || dialog.CancelButton != 0 {
		t.Fatalf("defaults = button %d, cancel %d; want Cancel", dialog.DefaultButton, dialog.CancelButton)
	}
	if len(dialog.Buttons) != 2 || dialog.Buttons[0] != "Cancel" || dialog.Buttons[1] != "Finish Merge" {
		t.Fatalf("buttons = %v; want Cancel/Finish Merge", dialog.Buttons)
	}
	if dialog.Title != "Finish merge?" || dialog.Message != "Commit the resolved merge?" || dialog.Detail != confirmation.Impact {
		t.Fatalf("dialog = %+v", dialog)
	}
}
