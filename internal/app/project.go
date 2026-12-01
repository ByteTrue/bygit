package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf8"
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

func (c *Controller) OpenProject(ctx context.Context, path string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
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
	c.state.Project = project
	c.state.Sidebar = session.Sidebar
	c.state.Entries = entries
	c.state.Documents = documents
	c.state.Document = active
	c.state.Window = session.Window
	c.state.Recoveries = recoveries
	c.state.CloseRequest = nil
	c.savedTexts = savedTexts
	c.savedText = ""
	c.drafts = make(map[documentKey]documentDraft)
	c.diffLayout = Automatic
	c.diffExpandUnchanged = false
	c.diffIgnoreWhitespace = false
	c.diffContextLines = 3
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

// CloneOptions describes one explicit system Git clone.
type CloneOptions struct {
	Source            string
	Destination       string
	RecurseSubmodules bool
}

// CloneProject clones the explicitly requested source and opens the new Project.
func (c *Controller) CloneProject(ctx context.Context, source, destination string) error {
	return c.CloneProjectWithOptions(ctx, CloneOptions{Source: source, Destination: destination})
}

// CloneProjectWithOptions delegates clone and submodule checkout behavior to Git.
func (c *Controller) CloneProjectWithOptions(ctx context.Context, options CloneOptions) error {
	if options.Source == "" {
		return errors.New("clone source is required")
	}
	if options.Destination == "" {
		return errors.New("clone destination is required")
	}
	root, err := filepath.Abs(options.Destination)
	if err != nil {
		return fmt.Errorf("resolve clone destination: %w", err)
	}
	args := []string{"clone"}
	if options.RecurseSubmodules {
		args = append(args, "--recurse-submodules")
	}
	args = append(args, "--", options.Source, root)
	if _, err := c.git.run(ctx, "", "clone", args...); err != nil {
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
	return canonicalPath(a) == canonicalPath(b)
}

// canonicalPath resolves symlinks in the parent so a path that does not exist
// (such as a missing worktree) still compares consistently with Git's output.
func canonicalPath(path string) string {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(absolute))
	if err != nil {
		return filepath.Clean(absolute)
	}
	return filepath.Join(parent, filepath.Base(absolute))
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
	c.preserveActiveDraftLocked()
	c.setActiveDocumentLocked(document)
	c.state.Documents = append(c.state.Documents, c.state.Document)
	c.savedTexts[c.state.Document.Path] = string(contents)
	c.savedText = string(contents)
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
	c.refreshMergeEditorLocked(c.state.Document.Path)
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
	if document.Area == Staged {
		return c.saveStagedDocument(ctx, root, document)
	}
	path := filepath.Join(root, filepath.FromSlash(document.Path))
	if err := os.WriteFile(path, []byte(document.Text), 0o644); err != nil {
		return fmt.Errorf("save document %s: %w", document.Path, err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Document.Path == document.Path {
		c.completeSaveLocked(document)
		if err := c.removeRecoveryLocked(c.state.Project.Root, document.Path); err != nil {
			return err
		}
	}
	return nil
}

func (c *Controller) preserveActiveDraftLocked() {
	current := c.state.Document
	if current.Path != "" && current.Dirty {
		c.drafts[documentKey{Path: current.Path, Area: current.Area}] = documentDraft{Text: current.Text}
	}
}

// activateDocumentLocked switches diff files without discarding their unsaved drafts.
func (c *Controller) activateDocumentLocked(path string, area ChangeArea, saved string) {
	if current := c.state.Document; current.Path == path && current.Area == area && current.Dirty {
		c.savedText = saved
		c.state.Document.Dirty = current.Text != saved
		return
	}
	c.preserveActiveDraftLocked()
	document := Document{Path: path, Name: filepath.Base(path), Text: saved, Area: area}
	if area != Staged {
		for _, open := range c.state.Documents {
			if open.Path == path && open.Dirty {
				document.Text = open.Text
				document.Dirty = true
			}
		}
	}
	key := documentKey{Path: path, Area: area}
	if draft, ok := c.drafts[key]; ok {
		document.Text = draft.Text
		document.Dirty = draft.Text != saved
		if !document.Dirty {
			delete(c.drafts, key)
		}
	}
	c.savedText = saved
	if area != Staged {
		c.savedTexts[path] = saved
	}
	c.setActiveDocumentLocked(document)
	c.refreshMergeEditorLocked(path)
}

func (c *Controller) completeSaveLocked(document Document) {
	key := documentKey{Path: document.Path, Area: document.Area}
	if draft, ok := c.drafts[key]; ok && draft.Text == document.Text {
		delete(c.drafts, key)
	}
	if c.state.Document.Path != document.Path || c.state.Document.Area != document.Area {
		return
	}
	c.savedText = document.Text
	c.state.Document.Dirty = c.state.Document.Text != document.Text
	if document.Area == WorkingTree {
		c.state.Document.ExternalChangePending = false
	}
	if c.state.Diff != nil && c.state.Diff.Path == document.Path && c.state.Diff.Area == document.Area {
		c.state.Diff.Dirty = c.state.Document.Dirty
	}
	if document.Area == Staged {
		return
	}
	c.savedTexts[document.Path] = document.Text
	for i := range c.state.Documents {
		if c.state.Documents[i].Path == document.Path {
			c.state.Documents[i] = c.state.Document
			c.state.Documents[i].Area = WorkingTree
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
}

func (c *Controller) hasUnsavedLocked(path string) bool {
	if c.state.Document.Path == path && c.state.Document.Dirty {
		return true
	}
	for _, document := range c.state.Documents {
		if document.Path == path && document.Dirty {
			return true
		}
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
