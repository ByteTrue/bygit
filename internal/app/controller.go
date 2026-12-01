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
	Root string
	Name string
}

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

type Recovery struct {
	Path          string
	OriginalText  string
	RecoveredText string
}

type State struct {
	Project      Project
	Sidebar      Sidebar
	Entries      []Entry
	Documents    []Document
	Document     Document
	Window       WindowState
	Recoveries   []Recovery
	CloseRequest *CloseRequest
	IsRepository bool
	Loading      bool
	Changes      []Change
	Selected     *Change
	Diff         *DiffView
	DiffLoading  bool
	Notification *Notification
}

type Controller struct {
	mu            sync.RWMutex
	state         State
	savedTexts    map[string]string
	stateDir      string
	configErr     error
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
		state: State{Sidebar: SidebarExplorer}, savedTexts: make(map[string]string),
		stateDir: stateDir, configErr: configErr, updates: make(chan struct{}, 1),
		ctx: ctx, cancel: cancel, browser: browser,
	}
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
	return snapshot
}

func (c *Controller) OpenProject(ctx context.Context, path string) error {
	root, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve project path: %w", err)
	}
	info, err := os.Stat(root)
	if err != nil {
		return fmt.Errorf("open project: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("open project: %s is not a directory", root)
	}
	canonicalRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("open project: %w", err)
	}
	entries, err := scanDirectory(ctx, root, "")
	if err != nil {
		return err
	}
	if c.configErr != nil {
		return fmt.Errorf("locate bygit state: %w", c.configErr)
	}
	session, err := c.loadSession(root)
	if err != nil {
		return err
	}
	documents := make([]Document, 0, len(session.Paths))
	savedTexts := make(map[string]string)
	for _, relative := range session.Paths {
		contents, err := readProjectFile(root, canonicalRoot, relative)
		if err != nil {
			return fmt.Errorf("restore document %s: %w", relative, err)
		}
		documents = append(documents, Document{Path: relative, Name: filepath.Base(relative), Text: string(contents)})
		savedTexts[relative] = string(contents)
	}
	recoveries, err := c.loadRecoveries(root, canonicalRoot)
	if err != nil {
		return err
	}
	active := Document{}
	for _, document := range documents {
		if document.Path == session.Active {
			active = document
		}
	}
	if active.Path == "" && len(documents) > 0 {
		active = documents[len(documents)-1]
	}
	if session.Sidebar == "" {
		session.Sidebar = SidebarExplorer
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.Project = Project{Root: root, Name: filepath.Base(root)}
	c.state.Sidebar = session.Sidebar
	c.state.Entries = entries
	c.state.Documents = documents
	c.state.Document = active
	c.state.Window = session.Window
	c.state.Recoveries = recoveries
	c.state.CloseRequest = nil
	c.savedTexts = savedTexts
	c.resetSourceControlLocked()
	c.markdownRoot = canonicalRoot
	c.setActiveDocumentLocked(active)
	return c.saveSessionLocked()
}

func (c *Controller) OpenDocument(ctx context.Context, relative string) error {
	c.mu.Lock()
	root := c.state.Project.Root
	markdownRoot := c.markdownRoot
	for _, document := range c.state.Documents {
		if document.Path == filepath.ToSlash(relative) {
			c.setActiveDocumentLocked(document)
			err := c.saveSessionLocked()
			c.mu.Unlock()
			return err
		}
	}
	c.mu.Unlock()
	if root == "" {
		return fmt.Errorf("open document: no project is open")
	}
	clean := filepath.Clean(filepath.FromSlash(relative))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return fmt.Errorf("open document: path %q is outside the Project root", relative)
	}
	path := filepath.Join(root, clean)
	if isMarkdownDocument(relative) {
		resolved, resolveErr := resolveMarkdownPath(markdownRoot, filepath.Join(markdownRoot, "_"), relative)
		if resolveErr != nil {
			return fmt.Errorf("open document %s: %w", relative, resolveErr)
		}
		path = resolved
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("open document %s: %w", relative, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	document := Document{
		Path: filepath.ToSlash(relative),
		Name: filepath.Base(relative),
		Text: string(contents),
	}
	c.setActiveDocumentLocked(document)
	c.state.Documents = append(c.state.Documents, c.state.Document)
	c.savedTexts[c.state.Document.Path] = string(contents)
	return c.saveSessionLocked()
}

func (c *Controller) setActiveDocumentLocked(document Document) {
	c.state.Document = document
	c.markdown = markdownView{}
	if document.Path != "" && isMarkdownDocument(document.Path) {
		path := filepath.Join(c.markdownRoot, filepath.FromSlash(document.Path))
		c.markdown = newMarkdownView(c.markdownRoot, path, document.Text)
	}
}

func (c *Controller) SelectDocument(relative string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, document := range c.state.Documents {
		if document.Path == relative {
			c.setActiveDocumentLocked(document)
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

func (c *Controller) EditDocument(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Document.Path == "" {
		return fmt.Errorf("edit document: no document is open")
	}
	if text == c.state.Document.Text {
		return nil
	}
	for _, recovery := range c.state.Recoveries {
		if recovery.Path == c.state.Document.Path {
			return fmt.Errorf("edit document: resolve recovery for %s first", recovery.Path)
		}
	}
	dirty := text != c.savedTexts[c.state.Document.Path]
	var err error
	if dirty {
		err = c.saveRecoveryLocked(c.state.Project.Root, c.state.Document.Path, text)
	} else {
		err = c.removeRecoveryLocked(c.state.Project.Root, c.state.Document.Path)
	}
	if err != nil {
		return err
	}
	c.state.Document.Text = text
	c.state.Document.Dirty = dirty
	for i := range c.state.Documents {
		if c.state.Documents[i].Path == c.state.Document.Path {
			c.state.Documents[i] = c.state.Document
		}
	}
	if c.markdown.document != nil {
		c.refreshMarkdownLocked()
	}
	return nil
}

func (c *Controller) SaveDocument(ctx context.Context) error {
	c.mu.RLock()
	root := c.state.Project.Root
	document := c.state.Document
	c.mu.RUnlock()
	if document.Path == "" {
		return fmt.Errorf("save document: no document is open")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	path := filepath.Join(root, filepath.FromSlash(document.Path))
	if err := os.WriteFile(path, []byte(document.Text), 0o644); err != nil {
		return fmt.Errorf("save document %s: %w", document.Path, err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Document.Path == document.Path {
		c.savedTexts[document.Path] = document.Text
		c.state.Document.Dirty = c.state.Document.Text != document.Text
		for i := range c.state.Documents {
			if c.state.Documents[i].Path == document.Path {
				c.state.Documents[i] = c.state.Document
			}
		}
		if err := c.removeRecoveryLocked(c.state.Project.Root, document.Path); err != nil {
			return err
		}
	}
	return nil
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

func readProjectFile(root, canonicalRoot, relative string) ([]byte, error) {
	clean := filepath.Clean(filepath.FromSlash(relative))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("path %q is outside the Project root", relative)
	}
	path := filepath.Join(root, clean)
	if isMarkdownDocument(relative) {
		resolved, err := resolveMarkdownPath(canonicalRoot, filepath.Join(canonicalRoot, "_"), filepath.ToSlash(clean))
		if err != nil {
			return nil, err
		}
		path = resolved
	}
	return os.ReadFile(path)
}

func scanDirectory(ctx context.Context, root, relative string) ([]Entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	path := filepath.Join(root, filepath.FromSlash(relative))
	items, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("read project directory %s: %w", relative, err)
	}
	entries := make([]Entry, 0, len(items))
	for _, item := range items {
		if !item.IsDir() {
			continue
		}
		entryPath := item.Name()
		if relative != "" {
			entryPath = relative + "/" + item.Name()
		}
		children, err := scanDirectory(ctx, root, entryPath)
		if err != nil {
			return nil, err
		}
		entries = append(entries, Entry{Path: entryPath, Name: item.Name(), Directory: true, Children: children})
	}
	for _, item := range items {
		if item.IsDir() {
			continue
		}
		entryPath := item.Name()
		if relative != "" {
			entryPath = relative + "/" + item.Name()
		}
		entries = append(entries, Entry{Path: entryPath, Name: item.Name()})
	}
	return entries, nil
}
