package desktop

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func TestExplorerEditorAndSaveShareControllerCommands(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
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

func TestMarkdownPreviewModesUseTheSharedController(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# Native preview\n\nA rendered paragraph.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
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
	controller := app.NewController()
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
	controller := app.NewController()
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

func TestSourceControlShowsRealChangesAndReadOnlyDiffControls(t *testing.T) {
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
	if !tt.HasText("Working Tree") || !tt.HasText("note.txt") {
		t.Fatalf("change list missing real Git change: %v", tt.Texts())
	}
	if err := tt.Click("note.txt"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(s app.State) bool { return !s.DiffLoading && s.Diff != nil })
	tt.Frame()
	for _, label := range []string{"Split", "Inline", "Ignore whitespace", "Expand context"} {
		if !tt.HasText(label) {
			t.Fatalf("Diff View lacks %q control: %v", label, tt.Texts())
		}
	}
	if err := tt.Click("Inline"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := controller.Snapshot().Diff.Layout; got != app.Inline {
		t.Fatalf("layout = %v, want Inline", got)
	}
}

func waitDesktopState(t *testing.T, controller *app.Controller, predicate func(app.State) bool) app.State {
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
			t.Fatalf("timed out waiting for desktop state: %#v", state)
		}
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
