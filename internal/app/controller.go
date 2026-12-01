package app

import (
	"context"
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
	Area  ChangeArea
}

type State struct {
	Project      Project
	Sidebar      Sidebar
	Entries      []Entry
	Document     Document
	IsRepository bool
	Loading      bool
	Changes      []Change
	Selected     *Change
	Diff         *DiffView
	DiffLoading  bool
	Notification *Notification
}

type documentKey struct {
	Path string
	Area ChangeArea
}

type documentDraft struct {
	Text string
}

type Controller struct {
	mu                   sync.RWMutex
	state                State
	savedText            string
	drafts               map[documentKey]documentDraft
	pendingDiscard       *DiscardConfirmation
	diffLayout           DiffLayout
	diffIgnoreWhitespace bool
	diffContextLines     int
	closed               bool
	statusVersion        uint64
	diffVersion          uint64
	updates              chan struct{}
	ctx                  context.Context
	cancel               context.CancelFunc
	wg                   sync.WaitGroup
}

func NewController() *Controller {
	ctx, cancel := context.WithCancel(context.Background())
	return &Controller{
		state: State{Sidebar: SidebarExplorer}, updates: make(chan struct{}, 1),
		drafts: make(map[documentKey]documentDraft), diffContextLines: 3, ctx: ctx, cancel: cancel,
	}
}

func (c *Controller) Snapshot() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return cloneState(c.state)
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
	entries, err := scanDirectory(ctx, root, "")
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.Project = Project{Root: root, Name: filepath.Base(root)}
	c.state.Sidebar = SidebarExplorer
	c.state.Entries = entries
	c.state.Document = Document{}
	c.resetSourceControlLocked()
	c.savedText = ""
	c.drafts = make(map[documentKey]documentDraft)
	c.diffLayout = Split
	c.diffIgnoreWhitespace = false
	c.diffContextLines = 3
	return nil
}

func (c *Controller) OpenDocument(ctx context.Context, relative string) error {
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if root == "" {
		return fmt.Errorf("open document: no project is open")
	}
	clean := filepath.Clean(filepath.FromSlash(relative))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return fmt.Errorf("open document: path %q is outside the Project root", relative)
	}
	path := filepath.Join(root, clean)
	contents, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("open document %s: %w", relative, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.activateDocumentLocked(filepath.ToSlash(relative), WorkingTree, string(contents))
	return nil
}

func (c *Controller) EditDocument(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Document.Path == "" {
		return fmt.Errorf("edit document: no document is open")
	}
	c.state.Document.Text = text
	c.state.Document.Dirty = text != c.savedText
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
	if document.Area == Staged {
		return c.saveStagedDocument(ctx, root, document)
	}
	path := filepath.Join(root, filepath.FromSlash(document.Path))
	if err := os.WriteFile(path, []byte(document.Text), 0o644); err != nil {
		return fmt.Errorf("save document %s: %w", document.Path, err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.completeSaveLocked(document)
	return nil
}

// activateDocumentLocked switches files without discarding an unsaved per-path draft.
func (c *Controller) completeSaveLocked(document Document) {
	key := documentKey{Path: document.Path, Area: document.Area}
	if draft, ok := c.drafts[key]; ok && draft.Text == document.Text {
		delete(c.drafts, key)
	}
	if c.state.Document.Path == document.Path && c.state.Document.Area == document.Area {
		c.savedText = document.Text
		c.state.Document.Dirty = c.state.Document.Text != document.Text
		if c.state.Diff != nil && c.state.Diff.Path == document.Path && c.state.Diff.Area == document.Area {
			c.state.Diff.Dirty = c.state.Document.Dirty
		}
	}
}

func (c *Controller) activateDocumentLocked(path string, area ChangeArea, saved string) {
	if current := c.state.Document; current.Path == path && current.Area == area && current.Dirty {
		c.savedText = saved
		c.state.Document.Dirty = current.Text != saved
		return
	}
	if current := c.state.Document; current.Path != "" && (current.Path != path || current.Area != area) && current.Dirty {
		c.drafts[documentKey{Path: current.Path, Area: current.Area}] = documentDraft{Text: current.Text}
	}
	document := Document{Path: path, Name: filepath.Base(path), Text: saved, Area: area}
	c.savedText = saved
	key := documentKey{Path: path, Area: area}
	if draft, ok := c.drafts[key]; ok {
		document.Text = draft.Text
		document.Dirty = draft.Text != saved
		if !document.Dirty {
			delete(c.drafts, key)
		}
	}
	c.state.Document = document
}

func (c *Controller) hasUnsavedLocked(path string) bool {
	if c.state.Document.Path == path && c.state.Document.Dirty {
		return true
	}
	for key := range c.drafts {
		if key.Path == path {
			return true
		}
	}
	return false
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
