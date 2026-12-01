// Package app exposes bygit's application behavior independently of its UI.
package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
)

type Sidebar string

const (
	SidebarExplorer      Sidebar = "Explorer"
	SidebarSourceControl Sidebar = "SourceControl"
)

type Project struct {
	Root           string
	Name           string
	RepositoryRoot string
}

func (p Project) IsRepository() bool { return p.RepositoryRoot != "" }

type Entry struct {
	Path      string
	Name      string
	Directory bool
	Children  []Entry
}

type Document struct {
	Path  string
	Name  string
	Text  string
	Dirty bool
}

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
	Browser   Browser
}

// State is the observable application state.
type State struct {
	Project      Project
	Sidebar      Sidebar
	Entries      []Entry
	Document     Document
	Language     Language
	Messages     Messages
	Appearance   Appearance
	Preferences  Preferences
	IsRepository bool
	Loading      bool
	Changes      []Change
	Selected     *Change
	Diff         *DiffView
	DiffLoading  bool
	Notification *Notification
}

// Controller is the public seam used by both the Native UI and behavior tests.
type Controller struct {
	mu            sync.RWMutex
	state         State
	savedText     string
	git           systemGit
	searchQuery   string
	searchAfter   int
	searchCancel  context.CancelFunc
	markdownRoot  string
	markdown      markdownView
	browser       Browser
	closed        bool
	statusVersion uint64
	diffVersion   uint64
	updates       chan struct{}
	ctx           context.Context
	cancel        context.CancelFunc
	wg            sync.WaitGroup
	system        System
	configDir     string
	locale        string
	dark          bool
}

// NewController creates a controller with default application preferences.
// The desktop entry point uses NewControllerWithOptions to load saved preferences.
func NewController(browsers ...Browser) *Controller {
	var browser Browser
	if len(browsers) != 0 {
		browser = browsers[0]
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Controller{
		state:   State{Sidebar: SidebarExplorer, Preferences: defaultPreferences()},
		updates: make(chan struct{}, 1),
		ctx:     ctx, cancel: cancel, browser: browser,
	}
}

// NewControllerWithOptions loads application-global preferences and desktop settings.
func NewControllerWithOptions(options Options) (*Controller, error) {
	preferences, err := loadPreferences(options.ConfigDir)
	if err != nil {
		return nil, err
	}
	c := NewController(options.Browser)
	c.state.Preferences = preferences
	c.system = options.System
	c.configDir = options.ConfigDir
	c.RefreshSystem()
	return c, nil
}

// Snapshot returns the current Project, editor, localization, and preference state.
func (c *Controller) Snapshot() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	state := cloneState(c.state)
	state.Language = languageForLocale(c.locale)
	state.Messages = messagesFor(state.Language)
	state.Appearance = Appearance{Source: ThemeSystem, Dark: c.dark}
	return state
}

func (c *Controller) OpenProject(ctx context.Context, path string) error {
	root, err := existingDirectory(path)
	if err != nil {
		return err
	}
	canonicalRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("open project: %w", err)
	}
	entries, err := scanDirectory(ctx, root, "")
	if err != nil {
		return err
	}
	project := Project{Root: root, Name: filepath.Base(root)}
	repositoryRoot, err := c.git.repositoryRoot(ctx, root)
	if err == nil {
		project.RepositoryRoot = repositoryRoot
		if sameDirectory(root, repositoryRoot) {
			project.RepositoryRoot = root
		}
	} else if !errors.Is(err, errNotGitRepository) {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.Project = project
	c.state.Sidebar = SidebarExplorer
	c.state.Entries = entries
	c.state.Document = Document{}
	c.resetSourceControlLocked()
	c.savedText = ""
	c.markdownRoot = canonicalRoot
	c.markdown = markdownView{}
	c.resetSearchCursor()
	if c.searchCancel != nil {
		c.searchCancel()
		c.searchCancel = nil
	}
	return nil
}

// State is retained as a convenience alias for Snapshot.
func (c *Controller) State() State { return c.Snapshot() }

// UpdatePreferences validates and atomically saves application-global typography.
func (c *Controller) UpdatePreferences(preferences Preferences) error {
	if err := preferences.validate(); err != nil {
		return err
	}
	c.mu.RLock()
	configDir := c.configDir
	c.mu.RUnlock()
	if err := savePreferences(configDir, preferences); err != nil {
		return err
	}
	c.mu.Lock()
	c.state.Preferences = preferences
	c.mu.Unlock()
	return nil
}

// RefreshSystem rereads the system language and appearance after a desktop change.
func (c *Controller) RefreshSystem() {
	locale, dark := "", false
	if c.system != nil {
		locale, dark = c.system.Locale(), c.system.DarkTheme()
	}
	c.mu.Lock()
	c.locale, c.dark = locale, dark
	c.mu.Unlock()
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
	File               string
	OpenProject        string
	Welcome            string
	Explorer           string
	NoFileSelected     string
	SelectFile         string
	FileOpenHint       string
}

func messagesFor(language Language) Messages {
	if language == SimplifiedChinese {
		return Messages{
			Preferences: "偏好设置", Commands: "命令", SearchCommands: "搜索命令", NoCommands: "没有匹配的命令",
			EditorTypography: "编辑器排版", EditorFontSize: "编辑器字体大小", EditorLineHeight: "编辑器行高",
			Save: "存储", Cancel: "取消", Close: "关闭", InvalidPreferences: "字体大小须为 10–32 点，行高须为 1.2–2.0。",
			File: "文件", OpenProject: "打开项目…", Welcome: "打开文件夹以浏览和编辑文件。", Explorer: "资源管理器",
			NoFileSelected: "未选择文件", SelectFile: "在资源管理器中选择文本文件", FileOpenHint: "文件将在这里打开以供编辑。",
		}
	}
	return Messages{
		Preferences: "Preferences", Commands: "Commands", SearchCommands: "Search commands", NoCommands: "No matching commands",
		EditorTypography: "Editor typography", EditorFontSize: "Editor font size", EditorLineHeight: "Editor line height",
		Save: "Save", Cancel: "Cancel", Close: "Close", InvalidPreferences: "Font size must be 10–32 points; line height must be 1.2–2.0.",
		File: "File", OpenProject: "Open Project…", Welcome: "Open a folder to browse and edit its files.", Explorer: "Explorer",
		NoFileSelected: "No file selected", SelectFile: "Select a text file in Explorer", FileOpenHint: "The file will open here for editing.",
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

func languageForLocale(locale string) Language {
	normalized := strings.ToLower(strings.ReplaceAll(locale, "_", "-"))
	if normalized == "zh" || strings.HasPrefix(normalized, "zh-hans") ||
		strings.HasPrefix(normalized, "zh-cn") || strings.HasPrefix(normalized, "zh-sg") {
		return SimplifiedChinese
	}
	return English
}
