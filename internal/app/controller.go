// Package app exposes bygit's application behavior independently of its UI.
package app

import "strings"

// Language is a user interface language supported by bygit.
type Language string

const (
	English           Language = "en"
	SimplifiedChinese Language = "zh-Hans"
)

// System supplies the desktop settings that bygit follows.
type System interface {
	Locale() string
	DarkTheme() bool
}

// Options configures a Controller. ConfigDir is application-global, not a
// Project directory, so every Project and window shares the same preferences.
type Options struct {
	ConfigDir string
	System    System
}

// Controller is the public seam used by both the Native UI and behavior tests.
type Controller struct {
	system      System
	configDir   string
	locale      string
	dark        bool
	preferences Preferences
}

// NewController creates an application controller.
func NewController(options Options) (*Controller, error) {
	preferences, err := loadPreferences(options.ConfigDir)
	if err != nil {
		return nil, err
	}
	c := &Controller{system: options.System, configDir: options.ConfigDir, preferences: preferences}
	c.RefreshSystem()
	return c, nil
}

// UpdatePreferences validates and atomically saves application-global typography.
func (c *Controller) UpdatePreferences(preferences Preferences) error {
	if err := preferences.validate(); err != nil {
		return err
	}
	if err := savePreferences(c.configDir, preferences); err != nil {
		return err
	}
	c.preferences = preferences
	return nil
}

// RefreshSystem rereads the system language and appearance after a desktop change.
func (c *Controller) RefreshSystem() {
	if c.system == nil {
		c.locale, c.dark = "", false
		return
	}
	c.locale, c.dark = c.system.Locale(), c.system.DarkTheme()
}

// Messages contains the user-visible strings in the current language.
type Messages struct {
	Preferences        string
	Commands           string
	SearchCommands     string
	NoCommands         string
	EditorTypography   string
	EditorFontSize     string
	EditorLineHeight   string
	Save               string
	Cancel             string
	Close              string
	InvalidPreferences string
}

func messagesFor(language Language) Messages {
	if language == SimplifiedChinese {
		return Messages{
			Preferences: "偏好设置", Commands: "命令", SearchCommands: "搜索命令", NoCommands: "没有匹配的命令",
			EditorTypography: "编辑器排版", EditorFontSize: "编辑器字体大小", EditorLineHeight: "编辑器行高",
			Save: "存储", Cancel: "取消", Close: "关闭", InvalidPreferences: "字体大小须为 10–32 点，行高须为 1.2–2.0。",
		}
	}
	return Messages{
		Preferences: "Preferences", Commands: "Commands", SearchCommands: "Search commands", NoCommands: "No matching commands",
		EditorTypography: "Editor typography", EditorFontSize: "Editor font size", EditorLineHeight: "Editor line height",
		Save: "Save", Cancel: "Cancel", Close: "Close", InvalidPreferences: "Font size must be 10–32 points; line height must be 1.2–2.0.",
	}
}

// AppearanceSource identifies where the light/dark choice comes from.
type AppearanceSource string

const ThemeSystem AppearanceSource = "system"

// Appearance describes the current system-following theme.
type Appearance struct {
	Source AppearanceSource
	Dark   bool
}

// State is the observable application state.
type State struct {
	Language    Language
	Messages    Messages
	Appearance  Appearance
	Preferences Preferences
}

// State returns a snapshot of the current application state.
func (c *Controller) State() State {
	appearance := Appearance{Source: ThemeSystem, Dark: c.dark}
	state := State{Appearance: appearance, Preferences: c.preferences}
	state.Language = languageForLocale(c.locale)
	state.Messages = messagesFor(state.Language)
	return state
}

func languageForLocale(locale string) Language {
	normalized := strings.ToLower(strings.ReplaceAll(locale, "_", "-"))
	if normalized == "zh" || strings.HasPrefix(normalized, "zh-hans") ||
		strings.HasPrefix(normalized, "zh-cn") || strings.HasPrefix(normalized, "zh-sg") {
		return SimplifiedChinese
	}
	return English
}
