package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Sidebar string

const (
	SidebarExplorer      Sidebar = "Explorer"
	SidebarSourceControl Sidebar = "SourceControl"
)

type WindowState struct {
	X          int
	Y          int
	Width      int
	Height     int
	Maximized  bool
	FullScreen bool
}

type CloseScope string

const (
	CloseTabScope    CloseScope = "tab"
	CloseWindowScope CloseScope = "window"
)

type CloseAction string

const (
	CloseCancel  CloseAction = "cancel"
	CloseSave    CloseAction = "save"
	CloseDiscard CloseAction = "discard"
)

type CloseRequest struct {
	Scope CloseScope
	Paths []string
}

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
	Path                  string
	Name                  string
	Text                  string
	Kind                  DocumentKind
	MediaType             string
	Size                  int64
	Dirty                 bool
	Area                  ChangeArea
	ExternalChangePending bool
}

type Recovery struct {
	Path          string
	OriginalText  string
	RecoveredText string
}

type Language string

const (
	English           Language = "en"
	SimplifiedChinese Language = "zh-Hans"
)

type System interface {
	Locale() string
	DarkTheme() bool
}

type Options struct {
	ConfigDir string
	System    System
	Browser   Browser
	Platform  Platform
	Version   string
	// Updates overrides the explicit update check; nil uses the build defaults.
	Updates *UpdateConfig
	// WatcherFactory overrides directory monitoring; nil uses the system watcher.
	WatcherFactory ProjectWatcherFactory
}

type State struct {
	Project                    Project
	Sidebar                    Sidebar
	Entries                    []Entry
	Documents                  []Document
	Document                   Document
	Window                     WindowState
	Recoveries                 []Recovery
	CloseRequest               *CloseRequest
	Language                   Language
	Messages                   Messages
	Appearance                 Appearance
	Preferences                Preferences
	IsRepository               bool
	Loading                    bool
	Changes                    []Change
	Submodules                 []Submodule
	Stashes                    []Stash
	SelectedStash              *Stash
	StashChanges               []Change
	Branches                   []Branch
	Tags                       []Tag
	Remotes                    []Remote
	RemoteBranches             []RemoteBranch
	CurrentBranch              string
	Merge                      MergeState
	History                    []HistoryCommit
	Operation                  *HistoryOperation
	HistoryPath                string
	HistoryGraph               *HistoryGraph
	HistorySelection           string
	AppVersion                 string
	Version                    *FileVersion
	CommitDiff                 *CommitDiff
	Blame                      *BlameView
	InlineBlame                *BlameView
	MultiDiff                  *MultiDiff
	Selected                   *Change
	Diff                       *DiffView
	DiffLoading                bool
	MergeEditor                *MergeEditor
	MergeEditorLoading         bool
	Notification               *Notification
	UpdateCheck                *UpdateCheck
	RemoteOperation            *RemoteOperation
	ExternalChangeNotification *Notification
	Watching                   bool
}

type documentKey struct {
	Path string
	Area ChangeArea
}

type documentDraft struct {
	Text string
}

type Controller struct {
	opMu                      sync.Mutex
	mu                        sync.RWMutex
	state                     State
	savedText                 string
	savedTexts                map[string]string
	drafts                    map[documentKey]documentDraft
	pendingDiscard            *DiscardConfirmation
	pendingStashDeletion      *StashDeletionConfirmation
	pendingStashDropAll       *StashDropAllConfirmation
	stashDropAllNonce         uint64
	pendingMergeFinish        *MergeFinishConfirmation
	mergeFinishNonce          uint64
	pendingUndoCommit         *UndoCommitConfirmation
	undoCommitNonce           uint64
	pendingBranchDelete       *BranchDeleteConfirmation
	branchDeleteNonce         uint64
	pendingRemoteBranchDelete *RemoteBranchDeleteConfirmation
	remoteBranchDeleteNonce   uint64
	pendingTagDelete          *LocalTagDeleteConfirmation
	tagDeleteNonce            uint64
	pendingRemoteTagDelete    *RemoteTagDeleteConfirmation
	remoteTagDeleteNonce      uint64
	pendingPushAllTags        *PushAllTagsConfirmation
	pushAllTagsNonce          uint64
	pendingRebase             *RebaseConfirmation
	rebaseNonce               uint64
	pendingRemoteChange       *RemoteChange
	remoteChangeNonce         uint64
	pendingForcePush          *ForcePushConfirmation
	forcePushNonce            uint64
	pendingLargeDocument      *LargeDocumentConfirmation
	largeDocumentNonce        uint64
	pendingWorktreeRemove     *WorktreeRemoveConfirmation
	worktreeRemoveNonce       uint64
	pendingWorktreeMigration  *WorktreeMigrationConfirmation
	worktreeMigrationNonce    uint64
	diffLayout                DiffLayout
	diffExpandUnchanged       bool
	diffIgnoreWhitespace      bool
	diffContextLines          int
	git                       systemGit
	stateDir                  string
	configErr                 error
	resolvedRoot              string
	platform                  Platform
	searchQuery               string
	searchAfter               int
	searchCancel              context.CancelFunc
	remoteCancel              context.CancelFunc
	markdownRoot              string
	watcherFactory            ProjectWatcherFactory
	watcher                   ProjectWatcher
	markdown                  markdownView
	browser                   Browser
	version                   string
	update                    UpdateConfig
	updateCancel              context.CancelFunc
	closed                    bool
	statusVersion             uint64
	notificationSource        notificationSource
	diffVersion               uint64
	mergeEditorVersion        uint64
	stashVersion              uint64
	refreshVersion            uint64
	updates                   chan struct{}
	ctx                       context.Context
	cancel                    context.CancelFunc
	wg                        sync.WaitGroup
	system                    System
	configDir                 string
	locale                    string
	dark                      bool
}

type storedRecovery struct {
	Version int    `json:"version"`
	Root    string `json:"root"`
	Path    string `json:"path"`
	Text    string `json:"text"`
}

type projectSession struct {
	Version int         `json:"version"`
	Root    string      `json:"root"`
	Paths   []string    `json:"paths"`
	Active  string      `json:"active"`
	Sidebar Sidebar     `json:"sidebar"`
	Window  WindowState `json:"window"`
}

func NewController(browsers ...Browser) *Controller {
	configDir, err := os.UserConfigDir()
	return newController(filepath.Join(configDir, "bygit"), err, browsers...)
}

func NewControllerWithStateDir(stateDir string, browsers ...Browser) *Controller {
	return newController(stateDir, nil, browsers...)
}

func newController(stateDir string, configErr error, browsers ...Browser) *Controller {
	var browser Browser
	if len(browsers) != 0 {
		browser = browsers[0]
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Controller{
		state: State{Sidebar: SidebarExplorer, Preferences: defaultPreferences()}, savedTexts: make(map[string]string),
		drafts: make(map[documentKey]documentDraft), diffContextLines: 3,
		stateDir: stateDir, configErr: configErr, updates: make(chan struct{}, 1),
		ctx: ctx, cancel: cancel, browser: browser, platform: systemPlatform{}, watcherFactory: watchProject,
		version: BuildVersion,
		update:  UpdateConfig{Feed: DefaultUpdateFeed, Timeout: defaultUpdateTimeout, Fetcher: httpUpdateFetcher{}},
	}
}

func NewControllerWithOptions(options Options) (*Controller, error) {
	preferences, err := loadPreferences(options.ConfigDir)
	if err != nil {
		return nil, err
	}
	c := NewController(options.Browser)
	c.state.Preferences = preferences
	c.system = options.System
	c.configDir = options.ConfigDir
	if options.Platform != nil {
		c.platform = options.Platform
	}
	if options.WatcherFactory != nil {
		c.watcherFactory = options.WatcherFactory
	}
	if options.Version != "" {
		c.version = options.Version
	}
	if options.Updates != nil {
		c.update = *options.Updates
		if c.update.Timeout <= 0 {
			c.update.Timeout = defaultUpdateTimeout
		}
		if c.update.Fetcher == nil {
			c.update.Fetcher = httpUpdateFetcher{}
		}
	}
	c.RefreshSystem()
	return c, nil
}

func (c *Controller) Snapshot() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	snapshot := cloneState(c.state)
	snapshot.Documents = append([]Document(nil), c.state.Documents...)
	snapshot.Recoveries = append([]Recovery(nil), c.state.Recoveries...)
	if c.state.CloseRequest != nil {
		request := *c.state.CloseRequest
		request.Paths = append([]string(nil), c.state.CloseRequest.Paths...)
		snapshot.CloseRequest = &request
	}
	snapshot.Language = languageForLocale(c.locale)
	snapshot.Messages = messagesFor(snapshot.Language)
	snapshot.Appearance = Appearance{Source: ThemeSystem, Dark: c.dark}
	snapshot.AppVersion = c.version
	return snapshot
}

func (c *Controller) setActiveDocumentLocked(document Document) {
	c.state.Document = document
	c.resetSearchCursor()
	c.markdown = markdownView{}
	if document.Path != "" && document.IsText() && isMarkdownDocument(document.Path) {
		path := filepath.Join(c.markdownRoot, filepath.FromSlash(document.Path))
		c.markdown = newMarkdownView(c.markdownRoot, path, document.Text)
	}
}

func (c *Controller) SelectDocument(relative string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, document := range c.state.Documents {
		if document.Path == relative {
			c.preserveActiveDraftLocked()
			document.Area = WorkingTree
			c.setActiveDocumentLocked(document)
			c.savedText = c.savedTexts[relative]
			delete(c.drafts, documentKey{Path: relative, Area: WorkingTree})
			return c.saveSessionLocked()
		}
	}
	return fmt.Errorf("select document: %s is not open", relative)
}

func (c *Controller) RequestCloseDocument(relative string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, document := range c.state.Documents {
		if document.Path == relative {
			if document.Dirty {
				c.state.CloseRequest = &CloseRequest{Scope: CloseTabScope, Paths: []string{relative}}
				return false, nil
			}
			c.closeDocumentLocked(relative)
			return true, c.saveSessionLocked()
		}
	}
	return false, fmt.Errorf("close document: %s is not open", relative)
}

func (c *Controller) RequestCloseWindow() (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var dirty []string
	for _, document := range c.state.Documents {
		if document.Dirty {
			dirty = append(dirty, document.Path)
		}
	}
	if len(dirty) == 0 {
		return true, nil
	}
	c.state.CloseRequest = &CloseRequest{Scope: CloseWindowScope, Paths: dirty}
	return false, nil
}

func (c *Controller) ResolveClose(action CloseAction) error {
	c.mu.RLock()
	request := c.state.CloseRequest
	c.mu.RUnlock()
	if request == nil {
		return fmt.Errorf("resolve close: no confirmation is pending")
	}
	if action == CloseCancel {
		c.mu.Lock()
		c.state.CloseRequest = nil
		c.mu.Unlock()
		return nil
	}
	if request.Scope == CloseWindowScope {
		switch action {
		case CloseSave:
			for _, path := range request.Paths {
				if err := c.SelectDocument(path); err != nil {
					return err
				}
				if err := c.SaveDocument(context.Background()); err != nil {
					return err
				}
			}
		case CloseDiscard:
			c.mu.Lock()
			for _, path := range request.Paths {
				if err := c.removeRecoveryLocked(c.state.Project.Root, path); err != nil {
					c.mu.Unlock()
					return err
				}
				for i := range c.state.Documents {
					if c.state.Documents[i].Path == path {
						c.state.Documents[i].Text = c.savedTexts[path]
						c.state.Documents[i].Dirty = false
						if c.state.Document.Path == path {
							c.state.Document = c.state.Documents[i]
						}
					}
				}
			}
			c.state.CloseRequest = nil
			c.mu.Unlock()
		default:
			return fmt.Errorf("resolve close: unknown action %q", action)
		}
		c.mu.Lock()
		c.state.CloseRequest = nil
		c.mu.Unlock()
		return nil
	}
	if request.Scope != CloseTabScope {
		return fmt.Errorf("resolve close: unsupported scope %q", request.Scope)
	}
	path := request.Paths[0]
	if action == CloseSave {
		if err := c.SelectDocument(path); err != nil {
			return err
		}
		if err := c.SaveDocument(context.Background()); err != nil {
			return err
		}
	} else if action != CloseDiscard {
		return fmt.Errorf("resolve close: unknown action %q", action)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if action == CloseDiscard {
		if err := c.removeRecoveryLocked(c.state.Project.Root, path); err != nil {
			return err
		}
	}
	c.closeDocumentLocked(path)
	c.state.CloseRequest = nil
	return c.saveSessionLocked()
}

func (c *Controller) closeDocumentLocked(relative string) {
	for i, document := range c.state.Documents {
		if document.Path != relative {
			continue
		}
		wasActive := c.state.Document.Path == relative
		c.state.Documents = append(c.state.Documents[:i], c.state.Documents[i+1:]...)
		delete(c.savedTexts, relative)
		if wasActive {
			active := Document{}
			if len(c.state.Documents) > 0 {
				if i >= len(c.state.Documents) {
					i = len(c.state.Documents) - 1
				}
				active = c.state.Documents[i]
			}
			c.setActiveDocumentLocked(active)
		}
		return
	}
}

func (c *Controller) SetSidebar(sidebar Sidebar) error {
	if sidebar != SidebarExplorer && sidebar != SidebarSourceControl {
		return fmt.Errorf("set sidebar: unknown sidebar %q", sidebar)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Project.Root == "" {
		return fmt.Errorf("set sidebar: no project is open")
	}
	c.state.Sidebar = sidebar
	return c.saveSessionLocked()
}

func (c *Controller) UpdateWindowState(window WindowState) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Project.Root == "" {
		return fmt.Errorf("update window state: no project is open")
	}
	c.state.Window = window
	return c.saveSessionLocked()
}

func (c *Controller) DiscardRecovery(relative string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, recovery := range c.state.Recoveries {
		if recovery.Path != relative {
			continue
		}
		if err := c.removeRecoveryLocked(c.state.Project.Root, relative); err != nil {
			return err
		}
		c.state.Recoveries = append(c.state.Recoveries[:i], c.state.Recoveries[i+1:]...)
		return nil
	}
	return fmt.Errorf("discard recovery: no recovery for %s", relative)
}

func (c *Controller) RestoreRecovery(relative string) error {
	c.mu.RLock()
	var recovery *Recovery
	for i := range c.state.Recoveries {
		if c.state.Recoveries[i].Path == relative {
			copy := c.state.Recoveries[i]
			recovery = &copy
			break
		}
	}
	open := false
	for _, document := range c.state.Documents {
		open = open || document.Path == relative
	}
	c.mu.RUnlock()
	if recovery == nil {
		return fmt.Errorf("restore recovery: no recovery for %s", relative)
	}
	if !open {
		if err := c.OpenDocument(context.Background(), relative); err != nil {
			return err
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, document := range c.state.Documents {
		if document.Path != relative {
			continue
		}
		document.Text = recovery.RecoveredText
		document.Dirty = true
		c.state.Documents[i] = document
		c.setActiveDocumentLocked(document)
	}
	for i := range c.state.Recoveries {
		if c.state.Recoveries[i].Path == relative {
			c.state.Recoveries = append(c.state.Recoveries[:i], c.state.Recoveries[i+1:]...)
			break
		}
	}
	return c.saveSessionLocked()
}

func (c *Controller) recoveryDir(root string) string {
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(c.stateDir, "recoveries", hex.EncodeToString(sum[:]))
}

func (c *Controller) recoveryPath(root, relative string) string {
	sum := sha256.Sum256([]byte(relative))
	return filepath.Join(c.recoveryDir(root), hex.EncodeToString(sum[:])+".json")
}

func (c *Controller) saveRecoveryLocked(root, relative, text string) error {
	contents, err := json.Marshal(storedRecovery{Version: 1, Root: root, Path: relative, Text: text})
	if err != nil {
		return fmt.Errorf("encode recovery: %w", err)
	}
	path := c.recoveryPath(root, relative)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create recovery directory: %w", err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".recovery-*")
	if err != nil {
		return fmt.Errorf("create recovery: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0o600); err != nil {
		temporary.Close()
		return fmt.Errorf("secure recovery: %w", err)
	}
	if _, err := temporary.Write(contents); err != nil {
		temporary.Close()
		return fmt.Errorf("write recovery: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close recovery: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("replace recovery: %w", err)
	}
	return nil
}

func (c *Controller) removeRecoveryLocked(root, relative string) error {
	if err := os.Remove(c.recoveryPath(root, relative)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove recovery for %s: %w", relative, err)
	}
	return nil
}

func (c *Controller) loadRecoveries(root, canonicalRoot string) ([]Recovery, error) {
	items, err := os.ReadDir(c.recoveryDir(root))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read recovery directory: %w", err)
	}
	recoveries := make([]Recovery, 0, len(items))
	for _, item := range items {
		if item.IsDir() || filepath.Ext(item.Name()) != ".json" {
			continue
		}
		contents, err := os.ReadFile(filepath.Join(c.recoveryDir(root), item.Name()))
		if err != nil {
			return nil, fmt.Errorf("read recovery: %w", err)
		}
		var stored storedRecovery
		if err := json.Unmarshal(contents, &stored); err != nil {
			return nil, fmt.Errorf("decode recovery %s: %w", item.Name(), err)
		}
		if stored.Version != 1 || stored.Root != root {
			return nil, fmt.Errorf("restore recovery %s: incompatible recovery", item.Name())
		}
		original, err := readProjectFile(root, canonicalRoot, stored.Path)
		if err != nil {
			return nil, fmt.Errorf("compare recovery for %s: %w", stored.Path, err)
		}
		recoveries = append(recoveries, Recovery{Path: stored.Path, OriginalText: string(original), RecoveredText: stored.Text})
	}
	return recoveries, nil
}

func (c *Controller) sessionPath(root string) string {
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(c.stateDir, "sessions", hex.EncodeToString(sum[:])+".json")
}

func (c *Controller) loadSession(root string) (projectSession, error) {
	session := projectSession{Version: 1, Root: root, Sidebar: SidebarExplorer}
	contents, err := os.ReadFile(c.sessionPath(root))
	if errors.Is(err, os.ErrNotExist) {
		return session, nil
	}
	if err != nil {
		return session, fmt.Errorf("read Project session: %w", err)
	}
	if err := json.Unmarshal(contents, &session); err != nil {
		return session, fmt.Errorf("decode Project session: %w", err)
	}
	if session.Version != 1 || session.Root != root {
		return session, fmt.Errorf("restore Project session: incompatible session")
	}
	return session, nil
}

func (c *Controller) saveSessionLocked() error {
	if c.state.Project.Root == "" {
		return nil
	}
	session := projectSession{
		Version: 1,
		Root:    c.state.Project.Root,
		Paths:   make([]string, 0, len(c.state.Documents)),
		Active:  c.state.Document.Path,
		Sidebar: c.state.Sidebar,
		Window:  c.state.Window,
	}
	for _, document := range c.state.Documents {
		session.Paths = append(session.Paths, document.Path)
	}
	contents, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("encode Project session: %w", err)
	}
	path := c.sessionPath(c.state.Project.Root)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create Project session directory: %w", err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".session-*")
	if err != nil {
		return fmt.Errorf("create Project session: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0o600); err != nil {
		temporary.Close()
		return fmt.Errorf("secure Project session: %w", err)
	}
	if _, err := temporary.Write(contents); err != nil {
		temporary.Close()
		return fmt.Errorf("write Project session: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close Project session: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("replace Project session: %w", err)
	}
	return nil
}

func projectFilePath(root, canonicalRoot, relative string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(relative))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q is outside the Project root", relative)
	}
	path := filepath.Join(root, clean)
	if isMarkdownDocument(relative) {
		resolved, err := resolveMarkdownPath(canonicalRoot, filepath.Join(canonicalRoot, "_"), filepath.ToSlash(clean))
		if err != nil {
			return "", err
		}
		path = resolved
	}
	return path, nil
}

func readProjectFile(root, canonicalRoot, relative string) ([]byte, error) {
	path, err := projectFilePath(root, canonicalRoot, relative)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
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
	Preferences             string
	Commands                string
	SearchCommands          string
	NoCommands              string
	EditorTypography        string
	EditorFontSize          string
	EditorLineHeight        string
	Save                    string
	Cancel                  string
	Close                   string
	InvalidPreferences      string
	File                    string
	OpenProject             string
	NewWindow               string
	OpenProjectInNewWindow  string
	Welcome                 string
	Explorer                string
	NoFileSelected          string
	SelectFile              string
	FileOpenHint            string
	CheckForUpdates         string
	CheckingForUpdates      string
	UpdateAvailable         string
	UpdateUpToDate          string
	UpdateCheckFailed       string
	UpdateFeedNotConfigured string
	UpdateCheckCancelled    string
	OpenReleasePage         string
}

func messagesFor(language Language) Messages {
	if language == SimplifiedChinese {
		return Messages{
			Preferences: "偏好设置", Commands: "命令", SearchCommands: "搜索命令", NoCommands: "没有匹配的命令",
			EditorTypography: "编辑器排版", EditorFontSize: "编辑器字体大小", EditorLineHeight: "编辑器行高",
			Save: "存储", Cancel: "取消", Close: "关闭", InvalidPreferences: "字体大小须为 10–32 点，行高须为 1.2–2.0。",
			File: "文件", OpenProject: "打开项目…", NewWindow: "新建窗口", OpenProjectInNewWindow: "在新窗口中打开项目…",
			Welcome: "打开文件夹以浏览和编辑文件。", Explorer: "资源管理器",
			NoFileSelected: "未选择文件", SelectFile: "在资源管理器中选择文本文件", FileOpenHint: "文件将在这里打开以供编辑。",
			CheckForUpdates: "检查更新…", CheckingForUpdates: "正在检查更新…",
			UpdateAvailable: "发现新版本 %s（当前 %s）。", UpdateUpToDate: "已是最新版本（ByGit %s）。",
			UpdateCheckFailed: "检查更新失败：%s", UpdateFeedNotConfigured: "未配置更新源",
			UpdateCheckCancelled: "已取消检查更新。", OpenReleasePage: "打开发布页",
		}
	}
	return Messages{
		Preferences: "Preferences", Commands: "Commands", SearchCommands: "Search commands", NoCommands: "No matching commands",
		EditorTypography: "Editor typography", EditorFontSize: "Editor font size", EditorLineHeight: "Editor line height",
		Save: "Save", Cancel: "Cancel", Close: "Close", InvalidPreferences: "Font size must be 10–32 points; line height must be 1.2–2.0.",
		File: "File", OpenProject: "Open Project…", NewWindow: "New Window", OpenProjectInNewWindow: "Open Project in New Window…",
		Welcome: "Open a folder to browse and edit its files.", Explorer: "Explorer",
		NoFileSelected: "No file selected", SelectFile: "Select a text file in Explorer", FileOpenHint: "The file will open here for editing.",
		CheckForUpdates: "Check for Updates…", CheckingForUpdates: "Checking for updates…",
		UpdateAvailable: "ByGit %s is available (current %s).", UpdateUpToDate: "ByGit %s is up to date.",
		UpdateCheckFailed: "Update check failed: %s", UpdateFeedNotConfigured: "No update feed is configured.",
		UpdateCheckCancelled: "Update check cancelled.", OpenReleasePage: "Open Release Page",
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
