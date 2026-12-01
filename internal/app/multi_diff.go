package app

import (
	"context"
	"fmt"
)

// MultiDiffFile connects an immutable review snapshot to the selectable Git change.
type MultiDiffFile struct {
	Change Change
	Diff   *DiffView
}

// MultiDiff is a centralized review of all current working, staged, untracked, and conflicted files.
type MultiDiff struct {
	Files []MultiDiffFile
}

// ShowMultiDiff reads all current changes from system Git without changing the index or worktree.
func (c *Controller) ShowMultiDiff(ctx context.Context) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	ignoreWhitespace := c.diffIgnoreWhitespace
	contextLines := c.diffContextLines
	c.mu.RUnlock()
	status, commandErr := runGit(ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	changes, parseErr := parseGitStatus(status.stdout)
	if commandErr != nil {
		return c.publishGitError("Could not open multi-diff", status, commandErr)
	}
	if parseErr != nil {
		return c.publishHistoryError("Could not open multi-diff", parseErr)
	}
	result := &MultiDiff{Files: make([]MultiDiffFile, 0, len(changes))}
	for _, change := range changes {
		diff, err := loadDiff(ctx, root, change, ignoreWhitespace, contextLines)
		if err != nil {
			return c.publishHistoryError("Could not open multi-diff for "+change.Path, err)
		}
		diff.Editable = false
		result.Files = append(result.Files, MultiDiffFile{Change: change, Diff: diff})
	}
	c.mu.Lock()
	if root != c.state.Project.Root || c.closed {
		c.mu.Unlock()
		return fmt.Errorf("open multi-diff: Project changed")
	}
	for i := range result.Files {
		c.prepareDiffViewLocked(result.Files[i].Diff)
	}
	c.diffVersion++
	c.state.Changes = changes
	c.state.IsRepository = true
	c.state.MultiDiff = result
	c.state.Blame = nil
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
