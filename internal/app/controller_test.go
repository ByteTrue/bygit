package app_test

import (
	"errors"
	"testing"

	"bygit/internal/app"
)

type fakeSystem struct {
	locale string
	dark   bool
}

func (s *fakeSystem) Locale() string  { return s.locale }
func (s *fakeSystem) DarkTheme() bool { return s.dark }

func TestControllerFallsBackToEnglishForUnsupportedLocales(t *testing.T) {
	for _, locale := range []string{"fr-FR", "zh-Hant", "not a locale", ""} {
		t.Run(locale, func(t *testing.T) {
			controller, err := app.NewController(app.Options{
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
	controller, err := app.NewController(app.Options{ConfigDir: t.TempDir(), System: system})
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
	controller, err := app.NewController(app.Options{ConfigDir: t.TempDir(), System: &fakeSystem{locale: "zh-Hans-CN"}})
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
	controller, err := app.NewController(app.Options{ConfigDir: configDir, System: &fakeSystem{locale: "en"}})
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
	reopened, err := app.NewController(app.Options{ConfigDir: configDir, System: &fakeSystem{locale: "en"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.State().Preferences; got != valid {
		t.Fatalf("saved preferences after rejected update = %+v, want %+v", got, valid)
	}
}

func TestTypographyPreferencesAreSharedAcrossProjectsAndWindows(t *testing.T) {
	configDir := t.TempDir()
	controller, err := app.NewController(app.Options{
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

	anotherWindow, err := app.NewController(app.Options{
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
	controller, err := app.NewController(app.Options{ConfigDir: t.TempDir(), System: system})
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
	controller, err := app.NewController(app.Options{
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
