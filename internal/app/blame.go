package app

import (
	"bufio"
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// BlameLine is Git's attribution for one current file line, including unsaved-on-disk working lines.
type BlameLine struct {
	Commit         string
	Line           int
	OriginalLine   int
	Author         string
	AuthorEmail    string
	AuthorTime     time.Time
	Summary        string
	Text           string
	Path           string
	PreviousCommit string
	PreviousPath   string
	NotCommitted   bool
}

// BlameView is a read-only, line-addressable attribution snapshot.
type BlameView struct {
	Path  string
	Lines []BlameLine
}

// ShowBlame attributes the current file, including uncommitted working-tree lines.
func (c *Controller) ShowBlame(ctx context.Context, path string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if _, err := projectPath(root, path); err != nil {
		return err
	}
	path = filepath.ToSlash(filepath.Clean(filepath.FromSlash(path)))
	blame, err := readBlame(ctx, root, path)
	if err != nil {
		return c.publishHistoryError("Could not blame "+path, err)
	}
	c.mu.Lock()
	if root != c.state.Project.Root || c.closed {
		c.mu.Unlock()
		return fmt.Errorf("blame file: Project changed")
	}
	c.diffVersion++
	c.state.Blame = blame
	c.state.MultiDiff = nil
	c.state.Selected = nil
	c.state.Diff = nil
	c.state.DiffLoading = false
	c.state.Version = nil
	c.state.CommitDiff = nil
	c.clearNotificationLocked()
	c.mu.Unlock()
	c.signal()
	return nil
}

// OpenBlameLine jumps from an attribution to the same structured commit diff
// as history. A working-tree line opens the revision its content is based on.
func (c *Controller) OpenBlameLine(ctx context.Context, index int) error {
	c.mu.RLock()
	blame := c.state.Blame
	if blame == nil || index < 0 || index >= len(blame.Lines) {
		c.mu.RUnlock()
		return fmt.Errorf("open blame line: line index is out of range")
	}
	line := blame.Lines[index]
	c.mu.RUnlock()
	commit := line.Commit
	path := blame.Path
	if line.NotCommitted {
		if line.PreviousCommit == "" {
			return fmt.Errorf("open blame line: working-tree line %d has no base commit", line.Line)
		}
		commit = line.PreviousCommit
		if line.PreviousPath != "" {
			path = line.PreviousPath
		}
	}
	return c.openCommitDiff(ctx, commit, path)
}

func readBlame(ctx context.Context, root, path string) (*BlameView, error) {
	result, err := runGit(ctx, root, "blame", "--line-porcelain", "--", path)
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	view := &BlameView{Path: path}
	scanner := bufio.NewScanner(strings.NewReader(result.stdout))
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	var current *BlameLine
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "\t") {
			if current == nil {
				return nil, fmt.Errorf("parse blame: content without a line header")
			}
			current.Text = strings.TrimPrefix(line, "\t")
			view.Lines = append(view.Lines, *current)
			current = nil
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 3 && isBlameObjectID(fields[0]) {
			original, originalErr := strconv.Atoi(fields[1])
			final, finalErr := strconv.Atoi(fields[2])
			if originalErr != nil || finalErr != nil {
				return nil, fmt.Errorf("parse blame line numbers: %q", line)
			}
			current = &BlameLine{Commit: fields[0], OriginalLine: original, Line: final, Path: path, NotCommitted: allZero(fields[0])}
			continue
		}
		if current == nil {
			continue
		}
		switch {
		case strings.HasPrefix(line, "author "):
			current.Author = strings.TrimPrefix(line, "author ")
		case strings.HasPrefix(line, "author-mail "):
			current.AuthorEmail = strings.Trim(strings.TrimPrefix(line, "author-mail "), "<>")
		case strings.HasPrefix(line, "author-time "):
			seconds, err := strconv.ParseInt(strings.TrimPrefix(line, "author-time "), 10, 64)
			if err != nil {
				return nil, fmt.Errorf("parse blame author time: %w", err)
			}
			current.AuthorTime = time.Unix(seconds, 0)
		case strings.HasPrefix(line, "summary "):
			current.Summary = strings.TrimPrefix(line, "summary ")
		case strings.HasPrefix(line, "previous "):
			previous := strings.SplitN(strings.TrimPrefix(line, "previous "), " ", 2)
			current.PreviousCommit = previous[0]
			if len(previous) == 2 {
				current.PreviousPath = previous[1]
			}
		case strings.HasPrefix(line, "filename "):
			current.Path = strings.TrimPrefix(line, "filename ")
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read blame: %w", err)
	}
	return view, nil
}

func isBlameObjectID(value string) bool {
	if len(value) != 40 && len(value) != 64 {
		return false
	}
	for _, char := range value {
		if !strings.ContainsRune("0123456789abcdefABCDEF", char) {
			return false
		}
	}
	return true
}

func allZero(value string) bool {
	return strings.Trim(value, "0") == ""
}

// ShowInlineBlame attributes the current file for the editor decoration. It is
// separate from ShowBlame so the dedicated Blame view keeps its own snapshot.
func (c *Controller) ShowInlineBlame(ctx context.Context, path string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if _, err := projectPath(root, path); err != nil {
		return err
	}
	path = filepath.ToSlash(filepath.Clean(filepath.FromSlash(path)))
	blame, err := readBlame(ctx, root, path)
	if err != nil {
		return c.publishHistoryError("Could not load inline blame for "+path, err)
	}
	c.mu.Lock()
	if root != c.state.Project.Root || c.closed {
		c.mu.Unlock()
		return fmt.Errorf("load inline blame: Project changed")
	}
	c.state.InlineBlame = blame
	c.clearNotificationLocked()
	c.mu.Unlock()
	c.signal()
	return nil
}

// HideInlineBlame removes the editor decoration without touching open documents.
func (c *Controller) HideInlineBlame() {
	c.mu.Lock()
	c.state.InlineBlame = nil
	c.mu.Unlock()
	c.signal()
}
