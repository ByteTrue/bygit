package app

import (
	"context"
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

type Controller struct {
	mu            sync.RWMutex
	state         State
	savedText     string
	git           systemGit
	closed        bool
	statusVersion uint64
	diffVersion   uint64
	updates       chan struct{}
	ctx           context.Context
	cancel        context.CancelFunc
	wg            sync.WaitGroup
}

func NewController() *Controller {
	ctx, cancel := context.WithCancel(context.Background())
	return &Controller{
		state: State{Sidebar: SidebarExplorer}, updates: make(chan struct{}, 1),
		ctx: ctx, cancel: cancel,
	}
}

func (c *Controller) Snapshot() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return cloneState(c.state)
}

func (c *Controller) OpenProject(ctx context.Context, path string) error {
	root, err := existingDirectory(path)
	if err != nil {
		return err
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
	c.state.Document = Document{
		Path: filepath.ToSlash(relative),
		Name: filepath.Base(relative),
		Text: string(contents),
	}
	c.savedText = string(contents)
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
	path := filepath.Join(root, filepath.FromSlash(document.Path))
	if err := os.WriteFile(path, []byte(document.Text), 0o644); err != nil {
		return fmt.Errorf("save document %s: %w", document.Path, err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Document.Path == document.Path {
		c.savedText = document.Text
		c.state.Document.Dirty = c.state.Document.Text != document.Text
	}
	return nil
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
