package app

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const maxTextBytes = 8 * 1024 * 1024

// TextTooLargeError protects the UI from loading an oversized text file.
type TextTooLargeError struct {
	Path  string
	Size  int64
	Limit int64
}

func (e *TextTooLargeError) Error() string {
	return fmt.Sprintf("open document %s: file is %d bytes; protection limit is %d bytes", e.Path, e.Size, e.Limit)
}

// Match identifies a literal match. Offset and Length count UTF-8 bytes;
// Line and Column are one-based, and Column counts Unicode code points.
type Match struct {
	Path   string
	Offset int
	Length int
	Line   int
	Column int
}

type ProjectFileSearch struct {
	Path    string
	Matches []Match
}

type SkippedFile struct {
	Path   string
	Reason string
}

type ProjectSearchResult struct {
	Files     []ProjectFileSearch
	Skipped   []SkippedFile
	Cancelled bool
	Err       error
}

type ProjectFileReplacement struct {
	Path         string
	Replacements int
	Saved        bool
}

type FileFailure struct {
	Path string
	Err  error
}

type ProjectReplaceResult struct {
	Files   []ProjectFileReplacement
	Skipped []SkippedFile
	Failed  []FileFailure
}

// FindText finds non-overlapping, case-sensitive matches in the current
// document, including edits that have not yet been saved.
func (c *Controller) FindText(query string) ([]Match, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	document := c.state.Document
	if document.Path == "" {
		return nil, fmt.Errorf("find text: no document is open")
	}
	return findMatches(document.Path, document.Text, query), nil
}

// ReplaceNext changes only the controller-owned document. SaveDocument writes it.
func (c *Controller) ReplaceNext(query, replacement string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	document := &c.state.Document
	if document.Path == "" {
		return false, fmt.Errorf("replace text: no document is open")
	}
	if query == "" {
		return false, nil
	}
	if c.searchQuery != query {
		c.searchQuery = query
		c.searchAfter = 0
	}
	index := strings.Index(document.Text[c.searchAfter:], query)
	if index < 0 {
		return false, nil
	}
	index += c.searchAfter
	updated := document.Text[:index] + replacement + document.Text[index+len(query):]
	next := index + len(replacement)
	if err := c.editDocumentLocked(updated); err != nil {
		return false, err
	}
	c.searchQuery = query
	c.searchAfter = next
	return true, nil
}

// ReplaceAll replaces every literal match in the current unsaved document.
func (c *Controller) ReplaceAll(query, replacement string) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	document := &c.state.Document
	if document.Path == "" {
		return 0, fmt.Errorf("replace text: no document is open")
	}
	if query == "" {
		return 0, nil
	}
	count := strings.Count(document.Text, query)
	if count == 0 {
		return 0, nil
	}
	updated := strings.ReplaceAll(document.Text, query, replacement)
	if err := c.editDocumentLocked(updated); err != nil {
		return 0, err
	}
	return count, nil
}

// SearchProject starts a background literal search. The returned cancel
// function is idempotent; the buffered channel receives one terminal result.
// Starting another search or a Project replacement cancels this task.
func (c *Controller) SearchProject(query string) (<-chan ProjectSearchResult, func(), error) {
	c.mu.Lock()
	if c.state.Project.Root == "" {
		c.mu.Unlock()
		return nil, nil, fmt.Errorf("search Project: no Project is open")
	}
	if c.searchCancel != nil {
		c.searchCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.searchCancel = cancel
	root := c.state.Project.Root
	openDocuments := make(map[string]string, len(c.state.Documents))
	for _, document := range c.state.Documents {
		openDocuments[document.Path] = document.Text
	}
	c.mu.Unlock()

	results := make(chan ProjectSearchResult, 1)
	go func() {
		results <- searchProject(ctx, root, openDocuments, query)
	}()
	return results, cancel, nil
}

func searchProject(ctx context.Context, root string, openDocuments map[string]string, query string) (result ProjectSearchResult) {
	if query == "" {
		return result
	}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		relative = filepath.ToSlash(relative)
		if relative == "." {
			return nil
		}
		if walkErr != nil {
			result.Skipped = append(result.Skipped, SkippedFile{Path: relative, Reason: walkErr.Error()})
			return nil
		}
		if relative == ".git" || strings.HasSuffix(relative, "/.git") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			result.Skipped = append(result.Skipped, SkippedFile{Path: relative, Reason: "not a regular file"})
			return nil
		}

		text, open := openDocuments[relative]
		if !open {
			info, err := entry.Info()
			if err != nil {
				result.Skipped = append(result.Skipped, SkippedFile{Path: relative, Reason: err.Error()})
				return nil
			}
			if info.Size() > maxTextBytes {
				result.Skipped = append(result.Skipped, SkippedFile{Path: relative, Reason: fmt.Sprintf("file exceeds %d-byte text protection limit", maxTextBytes)})
				return nil
			}
			contents, err := os.ReadFile(path)
			if err != nil {
				result.Skipped = append(result.Skipped, SkippedFile{Path: relative, Reason: err.Error()})
				return nil
			}
			if !utf8.Valid(contents) {
				result.Skipped = append(result.Skipped, SkippedFile{Path: relative, Reason: "binary or non-UTF-8 file"})
				return nil
			}
			text = string(contents)
		}
		matches := findMatches(relative, text, query)
		if len(matches) > 0 {
			result.Files = append(result.Files, ProjectFileSearch{Path: relative, Matches: matches})
		}
		return nil
	})
	if ctx.Err() != nil {
		result.Cancelled = true
		return result
	}
	if err != nil {
		result.Err = fmt.Errorf("search Project: %w", err)
	}
	return result
}

// ReplaceProject applies a literal replacement to the current Project. A dirty
// open document remains unsaved; all other changed files are written directly.
func (c *Controller) ReplaceProject(query, replacement string) (ProjectReplaceResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	root := c.state.Project.Root
	if root == "" {
		return ProjectReplaceResult{}, fmt.Errorf("replace Project: no Project is open")
	}
	if c.searchCancel != nil {
		c.searchCancel()
		c.searchCancel = nil
	}
	if query == "" {
		return ProjectReplaceResult{}, nil
	}

	var result ProjectReplaceResult
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		relative = filepath.ToSlash(relative)
		if relative == "." {
			return nil
		}
		if walkErr != nil {
			result.Failed = append(result.Failed, FileFailure{Path: relative, Err: walkErr})
			return nil
		}
		if relative == ".git" || strings.HasSuffix(relative, "/.git") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			result.Skipped = append(result.Skipped, SkippedFile{Path: relative, Reason: "not a regular file"})
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			result.Failed = append(result.Failed, FileFailure{Path: relative, Err: err})
			return nil
		}
		openIndex := -1
		for index := range c.state.Documents {
			if c.state.Documents[index].Path == relative {
				openIndex = index
				break
			}
		}
		text := ""
		if openIndex >= 0 {
			text = c.state.Documents[openIndex].Text
		} else {
			if info.Size() > maxTextBytes {
				result.Skipped = append(result.Skipped, SkippedFile{Path: relative, Reason: fmt.Sprintf("file exceeds %d-byte text protection limit", maxTextBytes)})
				return nil
			}
			contents, err := os.ReadFile(path)
			if err != nil {
				result.Failed = append(result.Failed, FileFailure{Path: relative, Err: err})
				return nil
			}
			if !utf8.Valid(contents) {
				result.Skipped = append(result.Skipped, SkippedFile{Path: relative, Reason: "binary or non-UTF-8 file"})
				return nil
			}
			text = string(contents)
		}
		count := strings.Count(text, query)
		if count == 0 {
			return nil
		}
		updated := strings.ReplaceAll(text, query, replacement)
		if openIndex >= 0 && c.state.Documents[openIndex].Dirty {
			if err := c.updateOpenDocumentLocked(relative, updated, false); err != nil {
				result.Failed = append(result.Failed, FileFailure{Path: relative, Err: err})
				return nil
			}
			result.Files = append(result.Files, ProjectFileReplacement{Path: relative, Replacements: count})
			return nil
		}
		if err := os.WriteFile(path, []byte(updated), info.Mode().Perm()); err != nil {
			if openIndex >= 0 {
				if updateErr := c.updateOpenDocumentLocked(relative, updated, false); updateErr != nil {
					result.Failed = append(result.Failed, FileFailure{Path: relative, Err: updateErr})
					return nil
				}
			}
			result.Failed = append(result.Failed, FileFailure{Path: relative, Err: err})
			return nil
		}
		if openIndex >= 0 {
			if err := c.updateOpenDocumentLocked(relative, updated, true); err != nil {
				result.Failed = append(result.Failed, FileFailure{Path: relative, Err: err})
				return nil
			}
		}
		result.Files = append(result.Files, ProjectFileReplacement{Path: relative, Replacements: count, Saved: true})
		return nil
	})
	if err != nil {
		return result, fmt.Errorf("replace Project: %w", err)
	}
	return result, nil
}

func (c *Controller) updateOpenDocumentLocked(relative, text string, saved bool) error {
	if c.state.Document.Path == relative && !saved {
		return c.editDocumentLocked(text)
	}
	dirty := text != c.savedTexts[relative]
	if saved {
		dirty = false
		c.savedTexts[relative] = text
	}
	var err error
	if dirty {
		err = c.saveRecoveryLocked(c.state.Project.Root, relative, text)
	} else {
		err = c.removeRecoveryLocked(c.state.Project.Root, relative)
	}
	if err != nil {
		return err
	}
	for index := range c.state.Documents {
		if c.state.Documents[index].Path != relative {
			continue
		}
		c.state.Documents[index].Text = text
		c.state.Documents[index].Dirty = dirty
		if c.state.Document.Path == relative {
			c.state.Document = c.state.Documents[index]
			c.resetSearchCursor()
			if c.markdown.document != nil {
				c.refreshMarkdownLocked()
			}
		}
		return nil
	}
	return nil
}

func findMatches(path, text, query string) []Match {
	if query == "" {
		return nil
	}
	var matches []Match
	for offset := 0; offset <= len(text)-len(query); {
		index := strings.Index(text[offset:], query)
		if index < 0 {
			break
		}
		index += offset
		line, column := textPosition(text, index)
		matches = append(matches, Match{Path: path, Offset: index, Length: len(query), Line: line, Column: column})
		offset = index + len(query)
	}
	return matches
}

func textPosition(text string, offset int) (line, column int) {
	line, lineStart := 1, 0
	for index, r := range text {
		if index >= offset {
			break
		}
		if r == '\n' {
			line++
			lineStart = index + 1
		}
	}
	return line, utf8.RuneCountInString(text[lineStart:offset]) + 1
}

func (c *Controller) resetSearchCursor() {
	c.searchQuery = ""
	c.searchAfter = 0
}

func resolveDocumentPath(root, relative string) (absolute, canonicalRelative string, err error) {
	if filepath.IsAbs(relative) {
		return "", "", fmt.Errorf("open document: path %q must be relative to the Project", relative)
	}
	clean := filepath.Clean(filepath.FromSlash(relative))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", "", fmt.Errorf("open document: path %q is outside the Project root", relative)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", "", fmt.Errorf("resolve Project root: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(root, clean))
	if err != nil {
		return "", "", fmt.Errorf("open document %s: %w", relative, err)
	}
	rel, err := filepath.Rel(resolvedRoot, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", "", fmt.Errorf("open document: path %q is outside the Project root", relative)
	}
	return resolved, filepath.ToSlash(rel), nil
}
