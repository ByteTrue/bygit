package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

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
	canonicalRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("open project: %w", err)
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
	c.resolvedRoot = canonicalRoot
	c.markdownRoot = canonicalRoot
	c.markdown = markdownView{}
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
	resolvedRoot, markdownRoot := c.resolvedRoot, c.markdownRoot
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
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(relative)))
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.Document = Document{
		Path: clean,
		Name: filepath.Base(clean),
		Text: string(contents),
	}
	c.savedText = string(contents)
	if isMarkdownDocument(clean) {
		c.markdown = newMarkdownView(markdownRoot, resolvedPath, string(contents))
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
