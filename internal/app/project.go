package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrNoProject     = errors.New("no Project is open")
	ErrNotRepository = errors.New("the current Project is not a Git repository")
)

// RepositoryState describes the repository backing Source Control.
type RepositoryState struct {
	RepositoryRoot string
}

// InitializeProject initializes an existing directory and opens it as the Project.
func (c *Controller) InitializeProject(ctx context.Context, path string) error {
	root, err := existingDirectory(path)
	if err != nil {
		return err
	}
	if _, err := c.git.run(ctx, root, "init", "init"); err != nil {
		return err
	}
	return c.OpenProject(ctx, root)
}

// CloneProject clones the explicitly requested source and opens the new Project.
func (c *Controller) CloneProject(ctx context.Context, source, destination string) error {
	if source == "" {
		return errors.New("clone source is required")
	}
	if destination == "" {
		return errors.New("clone destination is required")
	}
	root, err := filepath.Abs(destination)
	if err != nil {
		return fmt.Errorf("resolve clone destination: %w", err)
	}
	if _, err := c.git.run(ctx, "", "clone", "clone", "--", source, root); err != nil {
		return err
	}
	return c.OpenProject(ctx, filepath.Clean(root))
}

// SourceControl verifies that Source Control can operate on the open Project.
func (c *Controller) SourceControl(ctx context.Context) (RepositoryState, error) {
	project := c.Snapshot().Project
	if project.Root == "" {
		return RepositoryState{}, ErrNoProject
	}
	if !project.IsRepository() {
		return RepositoryState{}, ErrNotRepository
	}
	if _, err := c.git.run(ctx, project.RepositoryRoot, "status", "status", "--porcelain=v1", "--untracked-files=all"); err != nil {
		return RepositoryState{}, err
	}
	return RepositoryState{RepositoryRoot: project.RepositoryRoot}, nil
}

func sameDirectory(a, b string) bool {
	resolvedA, errA := filepath.EvalSymlinks(a)
	resolvedB, errB := filepath.EvalSymlinks(b)
	if errA == nil && errB == nil {
		return resolvedA == resolvedB
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

func existingDirectory(path string) (string, error) {
	if path == "" {
		return "", errors.New("Project path is required")
	}
	root, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve Project path: %w", err)
	}
	info, err := os.Stat(root)
	if err != nil {
		return "", fmt.Errorf("open Project: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("open Project: %s is not a directory", root)
	}
	return filepath.Clean(root), nil
}
func (c *Controller) OpenDocument(ctx context.Context, relative string) error {
	c.mu.RLock()
	root := c.state.Project.Root
	markdownRoot := c.markdownRoot
	c.mu.RUnlock()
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
	c.state.Document = Document{
		Path: filepath.ToSlash(relative),
		Name: filepath.Base(relative),
		Text: string(contents),
	}
	c.savedText = string(contents)
	if isMarkdownDocument(relative) {
		c.markdown = newMarkdownView(markdownRoot, path, string(contents))
	} else {
		c.markdown = markdownView{}
	}
	return nil
}

func (c *Controller) EditDocument(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Document.Path == "" {
		return fmt.Errorf("edit document: no document is open")
	}
	if c.state.Document.Text == text {
		return nil
	}
	c.state.Document.Text = text
	c.state.Document.Dirty = text != c.savedText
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
