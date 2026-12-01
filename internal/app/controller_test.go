package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"bygit/internal/app"
)

func TestOpenProjectShowsExplorerAndDirectoryTree(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"z-last.txt":    "last",
		"alpha.txt":     "first",
		"docs/guide.md": "# Guide\n",
	} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatalf("open ordinary directory: %v", err)
	}

	state := controller.Snapshot()
	if state.Project.Root != root || state.Project.Name != filepath.Base(root) {
		t.Fatalf("Project = %+v, want root %q", state.Project, root)
	}
	if state.Sidebar != app.SidebarExplorer {
		t.Fatalf("initial sidebar = %q, want Explorer", state.Sidebar)
	}
	wantTree := []app.Entry{
		{Path: "docs", Name: "docs", Directory: true, Children: []app.Entry{
			{Path: "docs/guide.md", Name: "guide.md"},
		}},
		{Path: "alpha.txt", Name: "alpha.txt"},
		{Path: "z-last.txt", Name: "z-last.txt"},
	}
	if !reflect.DeepEqual(state.Entries, wantTree) {
		t.Fatalf("Explorer tree = %#v, want %#v", state.Entries, wantTree)
	}
}

func TestSelectedTextCanBeEditedAndManuallySaved(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	original := "hello 世界 🌍" + "\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatalf("open text file: %v", err)
	}
	if got := controller.Snapshot().Document.Text; got != original {
		t.Fatalf("Document.Text = %q, want %q", got, original)
	}
	if controller.Snapshot().Document.Dirty {
		t.Fatal("newly opened document is dirty")
	}

	edited := "updated 中文 🚀" + "\nsecond line" + "\n"
	if err := controller.EditDocument(edited); err != nil {
		t.Fatalf("edit text: %v", err)
	}
	if !controller.Snapshot().Document.Dirty {
		t.Fatal("edited document is not marked dirty")
	}
	beforeSave, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(beforeSave) != original {
		t.Fatalf("edit wrote to disk before Save: %q", beforeSave)
	}

	if err := controller.SaveDocument(context.Background()); err != nil {
		t.Fatalf("manual Save: %v", err)
	}
	afterSave, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(afterSave) != edited {
		t.Fatalf("saved file = %q, want %q", afterSave, edited)
	}
	if controller.Snapshot().Document.Dirty {
		t.Fatal("document remains dirty after successful Save")
	}
}

func TestOpenDocumentCannotEscapeProjectRoot(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "project")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	secret := []byte("do not open")
	if err := os.WriteFile(filepath.Join(parent, "secret.txt"), secret, 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	if err := controller.OpenDocument(context.Background(), "../secret.txt"); err == nil {
		t.Fatal("opening a file outside the Project root succeeded")
	}
	if got := controller.Snapshot().Document.Path; got != "" {
		t.Fatalf("outside document was selected: %q", got)
	}
}

func TestOpeningAnotherProjectReplacesTheSingleWindowRoot(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	if err := os.WriteFile(filepath.Join(first, "first.txt"), []byte("first"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(second, "second.txt"), []byte("second"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "first.txt"); err != nil {
		t.Fatal(err)
	}

	if err := controller.OpenProject(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	state := controller.Snapshot()
	if state.Project.Root != second {
		t.Fatalf("Project.Root = %q, want replacement root %q", state.Project.Root, second)
	}
	if state.Document.Path != "" {
		t.Fatalf("previous Project document is still open: %+v", state.Document)
	}
	if len(state.Entries) != 1 || state.Entries[0].Path != "second.txt" {
		t.Fatalf("Explorer did not switch to replacement root: %+v", state.Entries)
	}
}

func TestFailedSavePreservesUnsavedChanges(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved edit"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := controller.SaveDocument(context.Background()); err == nil {
		t.Fatal("Save succeeded with a directory at the document path")
	}
	document := controller.Snapshot().Document
	if document.Text != "unsaved edit" || !document.Dirty {
		t.Fatalf("failed Save lost unsaved state: %+v", document)
	}
}

func TestControllerSupportsBackgroundCommandsWithUISnapshots(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 100 {
			_ = controller.EditDocument("background edit")
		}
	}()
	for {
		select {
		case <-done:
			return
		default:
			_ = controller.Snapshot()
		}
	}
}

type fakeSystem struct {
	locale string
	dark   bool
}

func (s *fakeSystem) Locale() string  { return s.locale }
func (s *fakeSystem) DarkTheme() bool { return s.dark }

func TestControllerFallsBackToEnglishForUnsupportedLocales(t *testing.T) {
	for _, locale := range []string{"fr-FR", "zh-Hant", "not a locale", ""} {
		t.Run(locale, func(t *testing.T) {
			controller, err := app.NewControllerWithOptions(app.Options{
				ConfigDir: t.TempDir(),
				System:    &fakeSystem{locale: locale},
			})
			if err != nil {
				t.Fatal(err)
			}
			state := controller.State()
			if state.Language != app.English || state.Messages.Preferences != "Preferences" {
				t.Fatalf("locale %q produced language %q and label %q, want English fallback", locale, state.Language, state.Messages.Preferences)
			}
		})
	}
}

func TestSystemLanguageChangeRefreshesShellLabels(t *testing.T) {
	system := &fakeSystem{locale: "en-US"}
	controller, err := app.NewControllerWithOptions(app.Options{ConfigDir: t.TempDir(), System: system})
	if err != nil {
		t.Fatal(err)
	}
	if got := controller.State().Messages; got.Commands != "Commands" || got.EditorFontSize != "Editor font size" || got.Save != "Save" {
		t.Fatalf("English shell labels = %+v", got)
	}

	system.locale = "zh-Hans"
	controller.RefreshSystem()
	if got := controller.State().Messages; got.Commands != "命令" || got.EditorFontSize != "编辑器字体大小" || got.Save != "存储" {
		t.Fatalf("Simplified Chinese shell labels = %+v", got)
	}
}

func TestBuiltInCommandsAreLocalizableSearchableAndExecutable(t *testing.T) {
	controller, err := app.NewControllerWithOptions(app.Options{ConfigDir: t.TempDir(), System: &fakeSystem{locale: "zh-Hans-CN"}})
	if err != nil {
		t.Fatal(err)
	}

	commands := controller.Commands("偏好")
	if len(commands) != 1 || commands[0].ID != app.CommandPreferences || commands[0].Title != "偏好设置" || !commands[0].Enabled {
		t.Fatalf("Commands(偏好) = %+v, want enabled localized Preferences", commands)
	}
	effect, err := controller.ExecuteCommand(app.CommandPreferences)
	if err != nil {
		t.Fatal(err)
	}
	if effect != app.OpenPreferences {
		t.Fatalf("ExecuteCommand effect = %q, want %q", effect, app.OpenPreferences)
	}
	if _, err := controller.ExecuteCommand(app.CommandID("not-a-command")); !errors.Is(err, app.ErrUnknownCommand) {
		t.Fatalf("unknown command error = %v, want ErrUnknownCommand", err)
	}
}

func TestInvalidTypographyDoesNotReplaceSavedPreferences(t *testing.T) {
	configDir := t.TempDir()
	controller, err := app.NewControllerWithOptions(app.Options{ConfigDir: configDir, System: &fakeSystem{locale: "en"}})
	if err != nil {
		t.Fatal(err)
	}
	valid := app.Preferences{EditorFontSize: 16, EditorLineHeight: 1.6}
	if err := controller.UpdatePreferences(valid); err != nil {
		t.Fatal(err)
	}

	invalid := app.Preferences{EditorFontSize: 9, EditorLineHeight: 1.6}
	if err := controller.UpdatePreferences(invalid); !errors.Is(err, app.ErrInvalidPreferences) {
		t.Fatalf("UpdatePreferences error = %v, want ErrInvalidPreferences", err)
	}
	if got := controller.State().Preferences; got != valid {
		t.Fatalf("preferences after rejected update = %+v, want %+v", got, valid)
	}
	reopened, err := app.NewControllerWithOptions(app.Options{ConfigDir: configDir, System: &fakeSystem{locale: "en"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.State().Preferences; got != valid {
		t.Fatalf("saved preferences after rejected update = %+v, want %+v", got, valid)
	}
}

func TestTypographyPreferencesAreSharedAcrossProjectsAndWindows(t *testing.T) {
	configDir := t.TempDir()
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: configDir,
		System:    &fakeSystem{locale: "en-US"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defaults := controller.State().Preferences
	if defaults.EditorFontSize != 13 || defaults.EditorLineHeight != 1.5 {
		t.Fatalf("defaults = %+v, want font size 13 and line height 1.5", defaults)
	}

	want := app.Preferences{EditorFontSize: 18, EditorLineHeight: 1.8}
	if err := controller.UpdatePreferences(want); err != nil {
		t.Fatal(err)
	}
	if got := controller.State().Preferences; got != want {
		t.Fatalf("updated preferences = %+v, want %+v", got, want)
	}

	anotherWindow, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: configDir,
		System:    &fakeSystem{locale: "en-US"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := anotherWindow.State().Preferences; got != want {
		t.Fatalf("preferences in another Project/window = %+v, want %+v", got, want)
	}
}

func TestControllerFollowsSystemLightAndDarkTheme(t *testing.T) {
	system := &fakeSystem{locale: "en-US", dark: true}
	controller, err := app.NewControllerWithOptions(app.Options{ConfigDir: t.TempDir(), System: system})
	if err != nil {
		t.Fatal(err)
	}
	if got := controller.State().Appearance; got.Source != app.ThemeSystem || !got.Dark {
		t.Fatalf("initial appearance = %+v, want dark system theme", got)
	}

	system.dark = false
	controller.RefreshSystem()
	if got := controller.State().Appearance; got.Source != app.ThemeSystem || got.Dark {
		t.Fatalf("updated appearance = %+v, want light system theme", got)
	}
}

func TestControllerFollowsSimplifiedChineseSystemLocale(t *testing.T) {
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(),
		System:    &fakeSystem{locale: "zh-CN"},
	})
	if err != nil {
		t.Fatal(err)
	}

	state := controller.State()
	if state.Language != app.SimplifiedChinese {
		t.Fatalf("language = %q, want %q", state.Language, app.SimplifiedChinese)
	}
	if state.Messages.Preferences != "偏好设置" {
		t.Fatalf("preferences label = %q, want 偏好设置", state.Messages.Preferences)
	}
}
