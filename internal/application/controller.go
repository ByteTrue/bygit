package application

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"
)

const maxTextBytes = 8 * 1024 * 1024

// TextTooLargeError protects the UI from opening an oversized text file.
// The caller can explain the size and limit before offering any explicit
// override; OpenText itself never loads the file.
type TextTooLargeError struct {
	Path  string
	Size  int64
	Limit int64
}

func (e *TextTooLargeError) Error() string {
	return fmt.Sprintf("open Text Editor %s: file is %d bytes; protection limit is %d bytes", e.Path, e.Size, e.Limit)
}

// TextDocument is the controller-owned state of an open Text Editor document.
type TextDocument struct {
	Path  string
	Text  string
	Dirty bool
}

// Match identifies a plain-text match. Offset and Length count UTF-8 bytes;
// Line and Column are one-based, and Column counts Unicode code points.
type Match struct {
	Path   string
	Offset int
	Length int
	Line   int
	Column int
}

// ProjectFileSearch groups all matches from one file in Project order.
type ProjectFileSearch struct {
	Path    string
	Matches []Match
}

// SkippedFile explains why a directory entry did not participate in a search.
type SkippedFile struct {
	Path   string
	Reason string
}

// ProjectSearchResult is the terminal result of one background search task.
type ProjectSearchResult struct {
	Files     []ProjectFileSearch
	Skipped   []SkippedFile
	Cancelled bool
	Err       error
}

type document struct {
	text        string
	dirty       bool
	searchQuery string
	searchAfter int
}

type Controller struct {
	mu            sync.Mutex
	projectRoot   string
	documents     map[string]*document
	searchCancel  context.CancelFunc
	searchVersion uint64
}

func NewController() *Controller {
	return &Controller{documents: make(map[string]*document)}
}

// OpenProject opens one local directory as the controller's only Project.
func (c *Controller) OpenProject(root string) error {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("open Project: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return fmt.Errorf("open Project: %w", err)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return fmt.Errorf("open Project: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("open Project: %s is not a directory", root)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.projectRoot = resolved
	c.documents = make(map[string]*document)
	return nil
}

// OpenText opens a Project-relative text file for immediate editing.
func (c *Controller) OpenText(path string) (TextDocument, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	resolved, relative, err := c.resolve(path)
	if err != nil {
		return TextDocument{}, err
	}
	if doc, ok := c.documents[relative]; ok {
		return publicDocument(relative, doc), nil
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return TextDocument{}, fmt.Errorf("open Text Editor %s: %w", relative, err)
	}
	if !info.Mode().IsRegular() {
		return TextDocument{}, fmt.Errorf("open Text Editor %s: not a regular file", relative)
	}
	if info.Size() > maxTextBytes {
		return TextDocument{}, &TextTooLargeError{Path: relative, Size: info.Size(), Limit: maxTextBytes}
	}
	contents, err := os.ReadFile(resolved)
	if err != nil {
		return TextDocument{}, fmt.Errorf("open Text Editor %s: %w", relative, err)
	}
	if !utf8.Valid(contents) {
		return TextDocument{}, fmt.Errorf("open Text Editor %s: binary or non-UTF-8 file", relative)
	}
	doc := &document{text: string(contents)}
	c.documents[relative] = doc
	return TextDocument{Path: relative, Text: doc.text, Dirty: doc.dirty}, nil
}

// ProjectFileReplacement reports whether one changed file was written to disk.
type ProjectFileReplacement struct {
	Path         string
	Replacements int
	Saved        bool
}

// FileFailure isolates a per-file failure without hiding successful files.
type FileFailure struct {
	Path string
	Err  error
}

// ProjectReplaceResult contains successful, skipped, and failed files.
type ProjectReplaceResult struct {
	Files   []ProjectFileReplacement
	Skipped []SkippedFile
	Failed  []FileFailure
}

// ReplaceProject applies a literal replacement to the current Project. Dirty
// open documents remain unsaved; all other changed files are written directly.
func (c *Controller) ReplaceProject(query, replacement string) (ProjectReplaceResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.projectRoot == "" {
		return ProjectReplaceResult{}, fmt.Errorf("replace Project: no Project is open")
	}
	if c.searchCancel != nil {
		c.searchCancel()
		c.searchCancel = nil
	}
	c.searchVersion++
	if query == "" {
		return ProjectReplaceResult{}, nil
	}

	var result ProjectReplaceResult
	err := filepath.WalkDir(c.projectRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		relative, relErr := filepath.Rel(c.projectRoot, path)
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
		doc, open := c.documents[relative]
		text := ""
		if open {
			text = doc.text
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
		if open && doc.dirty {
			doc.text = updated
			doc.searchQuery = ""
			doc.searchAfter = 0
			result.Files = append(result.Files, ProjectFileReplacement{Path: relative, Replacements: count})
			return nil
		}
		if err := os.WriteFile(path, []byte(updated), info.Mode().Perm()); err != nil {
			if open {
				doc.text = updated
				doc.dirty = true
				doc.searchQuery = ""
				doc.searchAfter = 0
			}
			result.Failed = append(result.Failed, FileFailure{Path: relative, Err: err})
			return nil
		}
		if open {
			doc.text = updated
			doc.dirty = false
			doc.searchQuery = ""
			doc.searchAfter = 0
		}
		result.Files = append(result.Files, ProjectFileReplacement{Path: relative, Replacements: count, Saved: true})
		return nil
	})
	if err != nil {
		return result, fmt.Errorf("replace Project: %w", err)
	}
	return result, nil
}

// SearchProject starts a background literal search. The returned cancel
// function is idempotent; the buffered result channel always receives one
// terminal result, including cancellation. Starting another search or a
// Project replacement cancels this task.
func (c *Controller) SearchProject(query string) (<-chan ProjectSearchResult, func(), error) {
	c.mu.Lock()
	if c.projectRoot == "" {
		c.mu.Unlock()
		return nil, nil, fmt.Errorf("search Project: no Project is open")
	}
	if c.searchCancel != nil {
		c.searchCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.searchCancel = cancel
	c.searchVersion++
	root := c.projectRoot
	openDocuments := make(map[string]string, len(c.documents))
	for path, doc := range c.documents {
		openDocuments[path] = doc.text
	}
	c.mu.Unlock()

	results := make(chan ProjectSearchResult, 1)
	go func() {
		result := searchProject(ctx, root, openDocuments, query)
		results <- result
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

// UpdateText replaces the controller-owned buffer with the Text Editor view's
// current contents. The view does not save or search behind the controller.
func (c *Controller) UpdateText(path, text string) (TextDocument, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	relative := filepath.ToSlash(filepath.Clean(path))
	doc, ok := c.documents[relative]
	if !ok {
		return TextDocument{}, fmt.Errorf("update text: %s is not open", relative)
	}
	if !utf8.ValidString(text) {
		return publicDocument(relative, doc), fmt.Errorf("update text %s: invalid UTF-8", relative)
	}
	if doc.text != text {
		doc.text = text
		doc.dirty = true
		doc.searchQuery = ""
		doc.searchAfter = 0
	}
	return publicDocument(relative, doc), nil
}

// ReplaceNext replaces the next match after the previous replacement in the
// current document. It changes only the unsaved document; SaveText writes it.
func (c *Controller) ReplaceNext(path, query, replacement string) (TextDocument, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	relative := filepath.ToSlash(filepath.Clean(path))
	doc, ok := c.documents[relative]
	if !ok {
		return TextDocument{}, false, fmt.Errorf("replace text: %s is not open", relative)
	}
	if query == "" {
		return publicDocument(relative, doc), false, nil
	}
	if doc.searchQuery != query {
		doc.searchQuery = query
		doc.searchAfter = 0
	}
	index := strings.Index(doc.text[doc.searchAfter:], query)
	if index < 0 {
		return publicDocument(relative, doc), false, nil
	}
	index += doc.searchAfter
	doc.text = doc.text[:index] + replacement + doc.text[index+len(query):]
	doc.searchAfter = index + len(replacement)
	doc.dirty = true
	return publicDocument(relative, doc), true, nil
}

// ReplaceAll replaces every literal match in the current unsaved document.
func (c *Controller) ReplaceAll(path, query, replacement string) (TextDocument, int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	relative := filepath.ToSlash(filepath.Clean(path))
	doc, ok := c.documents[relative]
	if !ok {
		return TextDocument{}, 0, fmt.Errorf("replace text: %s is not open", relative)
	}
	if query == "" {
		return publicDocument(relative, doc), 0, nil
	}
	count := strings.Count(doc.text, query)
	if count == 0 {
		return publicDocument(relative, doc), 0, nil
	}
	doc.text = strings.ReplaceAll(doc.text, query, replacement)
	doc.dirty = true
	doc.searchQuery = ""
	doc.searchAfter = 0
	return publicDocument(relative, doc), count, nil
}

// SaveText writes the current document to its real Project file.
func (c *Controller) SaveText(path string) (TextDocument, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	resolved, relative, err := c.resolve(path)
	if err != nil {
		return TextDocument{}, err
	}
	doc, ok := c.documents[relative]
	if !ok {
		return TextDocument{}, fmt.Errorf("save text: %s is not open", relative)
	}
	if err := os.WriteFile(resolved, []byte(doc.text), 0o600); err != nil {
		return publicDocument(relative, doc), fmt.Errorf("save Text Editor %s: %w", relative, err)
	}
	doc.dirty = false
	return publicDocument(relative, doc), nil
}

// FindText finds non-overlapping, case-sensitive plain-text matches in an
// open document, including edits that have not yet been saved.
func (c *Controller) FindText(path, query string) ([]Match, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	relative := filepath.ToSlash(filepath.Clean(path))
	doc, ok := c.documents[relative]
	if !ok {
		return nil, fmt.Errorf("find text: %s is not open", relative)
	}
	if query == "" {
		return nil, nil
	}

	return findMatches(relative, doc.text, query), nil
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
		matches = append(matches, Match{
			Path: path, Offset: index, Length: len(query), Line: line, Column: column,
		})
		offset = index + len(query)
	}
	return matches
}

func publicDocument(path string, doc *document) TextDocument {
	return TextDocument{Path: path, Text: doc.text, Dirty: doc.dirty}
}

func textPosition(text string, offset int) (line, column int) {
	line, column = 1, 1
	lineStart := 0
	for index, r := range text {
		if index >= offset {
			break
		}
		if r == '\n' {
			line++
			lineStart = index + 1
		}
	}
	column = utf8.RuneCountInString(text[lineStart:offset]) + 1
	return line, column
}

// resolve confines a user-supplied path to the open Project.
func (c *Controller) resolve(path string) (absolute, relative string, err error) {
	if c.projectRoot == "" {
		return "", "", fmt.Errorf("no Project is open")
	}
	if filepath.IsAbs(path) {
		return "", "", fmt.Errorf("path %s must be relative to the Project", path)
	}
	clean := filepath.Clean(path)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", "", fmt.Errorf("path %s is outside the Project", path)
	}
	absolute = filepath.Join(c.projectRoot, clean)
	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", "", fmt.Errorf("resolve %s: %w", path, err)
	}
	rel, err := filepath.Rel(c.projectRoot, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", "", fmt.Errorf("path %s is outside the Project", path)
	}
	return resolved, filepath.ToSlash(rel), nil
}
