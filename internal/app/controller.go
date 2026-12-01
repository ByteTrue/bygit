package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

var ErrConfirmationRequired = errors.New("deletion requires explicit confirmation")

type Controller struct {
	opMu         sync.Mutex
	mu           sync.RWMutex
	state        State
	savedText    string
	resolvedRoot string
	platform     Platform
}

func NewController(platforms ...Platform) *Controller {
	platform := Platform(systemPlatform{})
	if len(platforms) != 0 {
		platform = platforms[0]
	}
	return &Controller{state: State{Sidebar: SidebarExplorer}, platform: platform}
}

func (c *Controller) Snapshot() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
}

func (c *Controller) OpenProject(ctx context.Context, path string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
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
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("resolve project path: %w", err)
	}
	entries, err := scanDirectory(ctx, root, "")
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.resolvedRoot = resolvedRoot
	c.state.Project = Project{Root: root, Name: filepath.Base(root)}
	c.state.Sidebar = SidebarExplorer
	c.state.Entries = entries
	c.state.Document = Document{}
	c.savedText = ""
	return nil
}

func (c *Controller) OpenDocument(ctx context.Context, relative string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	path, err := c.projectPath(relative)
	if err != nil {
		return fmt.Errorf("open document %s: %w", relative, err)
	}
	c.mu.RLock()
	resolvedRoot := c.resolvedRoot
	c.mu.RUnlock()
	resolvedPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("open document %s: %w", relative, err)
	}
	if !pathWithin(resolvedRoot, resolvedPath) {
		return fmt.Errorf("open document %s: path resolves outside the Project", relative)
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
	c.opMu.Lock()
	defer c.opMu.Unlock()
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

func (c *Controller) RefreshExplorer(ctx context.Context) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	return c.refreshExplorer(ctx)
}

func (c *Controller) Reveal(ctx context.Context, relative string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	path, err := c.projectPath(relative)
	if err != nil {
		return fmt.Errorf("reveal %s: %w", relative, err)
	}
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("reveal %s: %w", relative, err)
	}
	if err := c.platform.Reveal(ctx, path); err != nil {
		return fmt.Errorf("reveal %s: %w", relative, err)
	}
	return nil
}

func (c *Controller) CopyPath(ctx context.Context, relative string) (string, error) {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	path, err := c.projectPath(relative)
	if err != nil {
		return "", fmt.Errorf("copy path %s: %w", relative, err)
	}
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("copy path %s: %w", relative, err)
	}
	if err := c.platform.CopyText(ctx, path); err != nil {
		return "", fmt.Errorf("copy path %s: %w", relative, err)
	}
	return path, nil
}

func (c *Controller) QuickOpen(ctx context.Context, query string) ([]string, error) {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if root == "" {
		return nil, fmt.Errorf("quick open: no Project is open")
	}
	query = strings.ToLower(strings.TrimSpace(query))
	matches := make([]string, 0)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if path == root {
			return nil
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if strings.Contains(strings.ToLower(relative), query) {
			matches = append(matches, relative)
			if len(matches) == 100 {
				return fs.SkipAll
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("quick open: %w", err)
	}
	return matches, nil
}

func (c *Controller) Delete(ctx context.Context, relative string, confirmed bool) error {
	if !confirmed {
		return ErrConfirmationRequired
	}
	c.opMu.Lock()
	defer c.opMu.Unlock()
	path, err := c.projectPath(relative)
	if err != nil {
		return fmt.Errorf("delete %s: %w", relative, err)
	}
	if _, err := os.Lstat(path); err != nil {
		return fmt.Errorf("delete %s: %w", relative, err)
	}
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("delete %s: %w", relative, err)
	}
	c.closeDeletedDocument(relative)
	return c.refreshExplorer(ctx)
}

func (c *Controller) closeDeletedDocument(deletedPath string) {
	deletedPath = filepath.ToSlash(filepath.Clean(filepath.FromSlash(deletedPath)))
	c.mu.Lock()
	defer c.mu.Unlock()
	path := c.state.Document.Path
	if path == deletedPath || strings.HasPrefix(path, deletedPath+"/") {
		c.state.Document = Document{}
	}
}

func (c *Controller) Move(ctx context.Context, relative, destinationPath string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	source, err := c.projectPath(relative)
	if err != nil {
		return fmt.Errorf("move %s: %w", relative, err)
	}
	destination, err := c.projectPath(destinationPath)
	if err != nil {
		return fmt.Errorf("move %s to %s: %w", relative, destinationPath, err)
	}
	if _, err := os.Lstat(destination); err == nil {
		return fmt.Errorf("move %s to %s: %w", relative, destinationPath, os.ErrExist)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("move %s to %s: %w", relative, destinationPath, err)
	}
	if err := os.Rename(source, destination); err != nil {
		return fmt.Errorf("move %s to %s: %w", relative, destinationPath, err)
	}
	c.retargetDocument(relative, destinationPath)
	return c.refreshExplorer(ctx)
}

func (c *Controller) Rename(ctx context.Context, relative, newName string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	source, err := c.projectPath(relative)
	if err != nil {
		return fmt.Errorf("rename %s: %w", relative, err)
	}
	if newName == "" || newName == "." || newName == ".." || filepath.Base(newName) != newName || strings.ContainsAny(newName, "/\\") {
		return fmt.Errorf("rename %s: invalid new name %q", relative, newName)
	}
	destination := filepath.Join(filepath.Dir(source), newName)
	if _, err := os.Lstat(destination); err == nil {
		return fmt.Errorf("rename %s to %s: %w", relative, newName, os.ErrExist)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("rename %s to %s: %w", relative, newName, err)
	}
	if err := os.Rename(source, destination); err != nil {
		return fmt.Errorf("rename %s to %s: %w", relative, newName, err)
	}
	destinationPath := filepath.ToSlash(filepath.Join(filepath.Dir(relative), newName))
	c.retargetDocument(relative, destinationPath)
	return c.refreshExplorer(ctx)
}

func (c *Controller) retargetDocument(sourcePath, destinationPath string) {
	sourcePath = filepath.ToSlash(filepath.Clean(filepath.FromSlash(sourcePath)))
	destinationPath = filepath.ToSlash(filepath.Clean(filepath.FromSlash(destinationPath)))
	c.mu.Lock()
	defer c.mu.Unlock()
	path := c.state.Document.Path
	if path == sourcePath {
		c.state.Document.Path = destinationPath
		c.state.Document.Name = filepath.Base(destinationPath)
	} else if strings.HasPrefix(path, sourcePath+"/") {
		c.state.Document.Path = destinationPath + strings.TrimPrefix(path, sourcePath)
	}
}

func (c *Controller) CreateDirectory(ctx context.Context, relative string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	path, err := c.projectPath(relative)
	if err != nil {
		return fmt.Errorf("create directory %s: %w", relative, err)
	}
	if err := os.Mkdir(path, 0o777); err != nil {
		return fmt.Errorf("create directory %s: %w", relative, err)
	}
	return c.refreshExplorer(ctx)
}

func (c *Controller) CreateFile(ctx context.Context, relative string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	path, err := c.projectPath(relative)
	if err != nil {
		return fmt.Errorf("create file %s: %w", relative, err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return fmt.Errorf("create file %s: %w", relative, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("create file %s: %w", relative, err)
	}
	return c.refreshExplorer(ctx)
}

func (c *Controller) refreshExplorer(ctx context.Context) error {
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	entries, err := scanDirectory(ctx, root, "")
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.state.Entries = entries
	c.mu.Unlock()
	return nil
}

func (c *Controller) projectPath(relative string) (string, error) {
	c.mu.RLock()
	root := c.state.Project.Root
	resolvedRoot := c.resolvedRoot
	c.mu.RUnlock()
	if root == "" {
		return "", fmt.Errorf("no Project is open")
	}
	if relative == "" || filepath.IsAbs(relative) {
		return "", fmt.Errorf("path must be relative to the Project")
	}
	clean := filepath.Clean(filepath.FromSlash(relative))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path must identify an item inside the Project")
	}
	path := filepath.Join(root, clean)
	resolvedParent, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	if !pathWithin(resolvedRoot, resolvedParent) {
		return "", fmt.Errorf("path resolves outside the Project")
	}
	return path, nil
}

func pathWithin(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && !filepath.IsAbs(relative)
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
