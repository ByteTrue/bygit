package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"unicode/utf8"
)

type Sidebar string

const SidebarExplorer Sidebar = "Explorer"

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

type State struct {
	Project  Project
	Sidebar  Sidebar
	Entries  []Entry
	Document Document
}

type Controller struct {
	mu           sync.RWMutex
	state        State
	savedText    string
	searchQuery  string
	searchAfter  int
	searchCancel context.CancelFunc
}

func NewController() *Controller {
	return &Controller{state: State{Sidebar: SidebarExplorer}}
}

func (c *Controller) Snapshot() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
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
	c.savedText = ""
	c.resetSearchCursor()
	if c.searchCancel != nil {
		c.searchCancel()
		c.searchCancel = nil
	}
	return nil
}

func (c *Controller) OpenDocument(ctx context.Context, relative string) error {
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if root == "" {
		return fmt.Errorf("open document: no project is open")
	}
	c.mu.RLock()
	current := c.state.Document
	c.mu.RUnlock()
	if current.Path == filepath.ToSlash(relative) && current.Dirty {
		return nil
	}
	path, canonical, err := resolveDocumentPath(root, relative)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("open document %s: %w", relative, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("open document %s: not a regular file", relative)
	}
	if info.Size() > maxTextBytes {
		return &TextTooLargeError{Path: canonical, Size: info.Size(), Limit: maxTextBytes}
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("open document %s: %w", relative, err)
	}
	if !utf8.Valid(contents) {
		return fmt.Errorf("open document %s: binary or non-UTF-8 file", relative)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.Document = Document{
		Path: canonical,
		Name: filepath.Base(canonical),
		Text: string(contents),
	}
	c.savedText = string(contents)
	c.resetSearchCursor()
	return nil
}

func (c *Controller) EditDocument(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Document.Path == "" {
		return fmt.Errorf("edit document: no document is open")
	}
	if c.state.Document.Text != text {
		c.state.Document.Text = text
		c.state.Document.Dirty = text != c.savedText
		c.resetSearchCursor()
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
