package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf8"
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
	c.resolvedRoot = canonicalRoot
	c.markdownRoot = canonicalRoot
	c.setActiveDocumentLocked(active)
	c.resetSearchCursor()
	if c.searchCancel != nil {
		c.searchCancel()
		c.searchCancel = nil
	}
	err = c.saveSessionLocked()
	c.mu.Unlock()
	if err == nil {
		c.startProjectWatcher(root)
	}
	return err
}

func (c *Controller) OpenDocument(ctx context.Context, relative string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	canonical := filepath.ToSlash(filepath.Clean(filepath.FromSlash(relative)))
	c.mu.RLock()
	resolvedRoot := c.resolvedRoot
	for _, document := range c.state.Documents {
		if document.Path == canonical {
			c.mu.RUnlock()
			return c.SelectDocument(canonical)
		}
	}
	c.mu.RUnlock()
	path, err := c.projectPath(relative)
	if err != nil {
		return fmt.Errorf("open document %s: %w", relative, err)
	}
	resolvedPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("open document %s: %w", relative, err)
	}
	if !pathWithin(resolvedRoot, resolvedPath) {
		return fmt.Errorf("open document %s: path resolves outside the Project", relative)
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("open document %s: %w", canonical, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("open document %s: not a regular file", canonical)
	}
	if info.Size() > maxTextBytes {
		return &TextTooLargeError{Path: canonical, Size: info.Size(), Limit: maxTextBytes}
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("open document %s: %w", canonical, err)
	}
	if !utf8.Valid(contents) {
		return fmt.Errorf("open document %s: binary or non-UTF-8 file", canonical)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	document := Document{
		Path: canonical,
		Name: filepath.Base(canonical),
		Text: string(contents),
	}
	c.setActiveDocumentLocked(document)
	c.state.Documents = append(c.state.Documents, c.state.Document)
	c.savedTexts[c.state.Document.Path] = string(contents)
	return c.saveSessionLocked()
}

func (c *Controller) EditDocument(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.editDocumentLocked(text)
}

func (c *Controller) editDocumentLocked(text string) error {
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
	c.resetSearchCursor()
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
		c.savedTexts[document.Path] = document.Text
		c.state.Document.Dirty = c.state.Document.Text != document.Text
		c.state.Document.ExternalChangePending = false
		for i := range c.state.Documents {
			if c.state.Documents[i].Path == document.Path {
				c.state.Documents[i] = c.state.Document
			}
		}
		pending := false
		for _, open := range c.state.Documents {
			pending = pending || open.ExternalChangePending
		}
		if !pending && c.state.ExternalChangeNotification != nil &&
			c.state.ExternalChangeNotification.Summary == "External Change detected; unsaved changes were preserved" {
			c.state.ExternalChangeNotification = nil
		}
		if err := c.removeRecoveryLocked(c.state.Project.Root, document.Path); err != nil {
			return err
		}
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
