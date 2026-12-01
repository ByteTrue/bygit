package app

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// MarkdownMode controls how the Text Editor and Markdown Preview are arranged.
type MarkdownMode string

const (
	MarkdownSource  MarkdownMode = "source"
	MarkdownPreview MarkdownMode = "preview"
	MarkdownSplit   MarkdownMode = "split"
)

// Browser opens a URL only after an explicit user command.
type Browser interface {
	OpenURL(url string) error
}

var (
	ErrRemoteContent = errors.New("remote content is disabled in Markdown Preview")
	ErrPathEscape    = errors.New("local path leaves the Project root")
	ErrUnsafeLink    = errors.New("unsafe Markdown link")
)

// MarkdownWarning describes content omitted by the safe preview policy.
type MarkdownWarning struct {
	Destination string
	Message     string
}

// MarkdownState is the application-controller snapshot shared by tests and UI.
type MarkdownState struct {
	Path     string
	Source   string
	Mode     MarkdownMode
	Editable bool
	Dirty    bool
	Document *parser.Document
	Warnings []MarkdownWarning
	Notice   string
	Anchor   string
}

type markdownView struct {
	mode     MarkdownMode
	document *parser.Document
	warnings []MarkdownWarning
	notice   string
	anchor   string
}

func newMarkdownView(root, path, source string) markdownView {
	document := parser.Parse(source)
	return markdownView{
		mode:     MarkdownSource,
		document: document,
		warnings: markdownWarnings(root, path, document),
	}
}

func isMarkdownDocument(path string) bool {
	extension := strings.ToLower(filepath.Ext(path))
	return extension == ".md" || extension == ".markdown"
}

func (c *Controller) refreshMarkdownLocked() {
	path := filepath.Join(c.markdownRoot, filepath.FromSlash(c.state.Document.Path))
	source := c.state.Document.Text
	c.markdown.document = parser.Parse(source)
	c.markdown.warnings = markdownWarnings(c.markdownRoot, path, c.markdown.document)
}

func (c *Controller) OpenMarkdown(path string) error {
	if !isMarkdownDocument(path) {
		return errors.New("open Markdown: not a Markdown document")
	}
	return c.OpenDocument(context.Background(), path)
}

func (c *Controller) EditMarkdown(source string) error {
	c.mu.RLock()
	open := c.markdown.document != nil
	c.mu.RUnlock()
	if !open {
		return errors.New("no Markdown document is open")
	}
	return c.EditDocument(source)
}

func (c *Controller) SetMarkdownMode(mode MarkdownMode) error {
	switch mode {
	case MarkdownSource, MarkdownPreview, MarkdownSplit:
	default:
		return errors.New("unknown Markdown view mode")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.markdown.document == nil {
		return errors.New("no Markdown document is open")
	}
	c.markdown.mode = mode
	return nil
}

func (c *Controller) SaveMarkdown() error {
	c.mu.RLock()
	open := c.markdown.document != nil
	c.mu.RUnlock()
	if !open {
		return errors.New("no Markdown document is open")
	}
	return c.SaveDocument(context.Background())
}

func (c *Controller) OpenMarkdownLink(destination string) error {
	parsed, err := url.Parse(destination)
	if err != nil {
		return err
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https", "mailto":
		if c.browser == nil {
			return errors.New("system browser is unavailable")
		}
		return c.browser.OpenURL(destination)
	case "":
		if parsed.Host != "" {
			return c.blockMarkdownLink(destination, ErrUnsafeLink)
		}
		if parsed.Path == "" && parsed.Fragment != "" {
			c.mu.Lock()
			c.markdown.anchor = parsed.Fragment
			c.markdown.notice = ""
			c.mu.Unlock()
			return nil
		}
		c.mu.RLock()
		root, documentPath := c.markdownRoot, c.state.Document.Path
		mode, dirty := c.markdown.mode, c.state.Document.Dirty
		open := c.markdown.document != nil
		c.mu.RUnlock()
		if !open {
			return errors.New("no Markdown document is open")
		}
		if dirty {
			return errors.New("save Markdown changes before following a local link")
		}
		absoluteDocument := filepath.Join(root, filepath.FromSlash(documentPath))
		resolved, err := resolveMarkdownPath(root, absoluteDocument, parsed.Path)
		if err != nil {
			return c.blockMarkdownLink(destination, err)
		}
		if !isMarkdownDocument(resolved) {
			return c.blockMarkdownLink(destination, errors.New("local link is not a Markdown document"))
		}
		relative, err := filepath.Rel(root, resolved)
		if err != nil {
			return err
		}
		if err := c.OpenMarkdown(filepath.ToSlash(relative)); err != nil {
			return err
		}
		c.mu.Lock()
		c.markdown.mode = mode
		c.markdown.anchor = parsed.Fragment
		c.markdown.notice = ""
		c.mu.Unlock()
		return nil
	default:
		return c.blockMarkdownLink(destination, ErrUnsafeLink)
	}
}

func (c *Controller) blockMarkdownLink(destination string, reason error) error {
	c.mu.Lock()
	c.markdown.notice = reason.Error() + ": " + destination
	c.mu.Unlock()
	return reason
}

func (c *Controller) LoadMarkdownImage(destination string) ([]byte, error) {
	c.mu.RLock()
	root, documentPath := c.markdownRoot, c.state.Document.Path
	open := c.markdown.document != nil
	c.mu.RUnlock()
	if !open {
		return nil, errors.New("no Markdown document is open")
	}
	absoluteDocument := filepath.Join(root, filepath.FromSlash(documentPath))
	path, err := resolveMarkdownPath(root, absoluteDocument, destination)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func resolveMarkdownPath(root, documentPath, destination string) (string, error) {
	if isRemoteDestination(destination) {
		return "", ErrRemoteContent
	}
	parsed, err := url.Parse(destination)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" {
		return "", ErrUnsafeLink
	}
	decoded, err := url.PathUnescape(parsed.Path)
	if err != nil || strings.ContainsRune(decoded, 0) || strings.Contains(decoded, `\`) {
		return "", ErrUnsafeLink
	}
	path := filepath.FromSlash(decoded)
	if filepath.IsAbs(path) {
		if resolved, resolveErr := filepath.EvalSymlinks(path); resolveErr == nil {
			path = resolved
		}
	} else {
		path = filepath.Join(filepath.Dir(documentPath), path)
	}
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return "", err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", ErrPathEscape
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return path, nil
	}
	relative, err = filepath.Rel(root, resolved)
	if err != nil {
		return "", err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", ErrPathEscape
	}
	return resolved, nil
}

func isRemoteDestination(destination string) bool {
	lower := strings.ToLower(strings.TrimSpace(destination))
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "//")
}

func markdownWarnings(root, documentPath string, document *parser.Document) []MarkdownWarning {
	var warnings []MarkdownWarning
	for i := 0; i < document.Len(); i++ {
		switch document.Block(i).Kind {
		case parser.Paragraph, parser.Heading, parser.TableCell:
		default:
			continue
		}
		for _, inline := range document.Inlines(i) {
			if inline.Kind != parser.Image {
				continue
			}
			if _, err := resolveMarkdownPath(root, documentPath, inline.Dest); err != nil {
				warnings = append(warnings, MarkdownWarning{Destination: inline.Dest, Message: err.Error()})
			}
		}
	}
	return warnings
}

func (c *Controller) MarkdownState() MarkdownState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	state := MarkdownState{
		Mode:     c.markdown.mode,
		Document: c.markdown.document,
		Warnings: append([]MarkdownWarning(nil), c.markdown.warnings...),
		Notice:   c.markdown.notice,
		Anchor:   c.markdown.anchor,
	}
	if c.markdown.document != nil {
		state.Path = c.state.Document.Path
		state.Source = c.state.Document.Text
		state.Editable = true
		state.Dirty = c.state.Document.Dirty
	}
	return state
}
