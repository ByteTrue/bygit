package app

import (
	"context"
	"errors"
	"fmt"
	"os"
)

// StageAll writes every saved tracked and untracked change into the real index.
// It is all-or-nothing at the safety boundary: one unsaved edit or an unresolved
// conflict marker rejects the batch before Git runs.
func (c *Controller) StageAll(ctx context.Context) error {
	c.mu.RLock()
	root := c.state.Project.Root
	selected := c.state.Selected
	c.mu.RUnlock()
	if root == "" {
		return fmt.Errorf("stage all: no Project is open")
	}
	changes, _, err := readSourceControlStatus(ctx, root)
	if err != nil {
		return c.publishGitError("Could not stage all changes", gitResult{}, err)
	}
	for _, change := range changes {
		c.mu.RLock()
		dirty := c.hasUnsavedLocked(change.Path)
		c.mu.RUnlock()
		if dirty {
			return fmt.Errorf("stage all: %s has unsaved edits; save or keep editing before staging all changes", change.Path)
		}
		if change.Area == Conflicts {
			path, pathErr := projectPath(root, change.Path)
			if pathErr != nil {
				return fmt.Errorf("stage all: %w", pathErr)
			}
			contents, readErr := os.ReadFile(path)
			if readErr != nil {
				if !errors.Is(readErr, os.ErrNotExist) {
					return fmt.Errorf("stage all: read %s: %w", change.Path, readErr)
				}
				continue
			}
			if _, hasMarkers := parseMergeConflicts(string(contents)); hasMarkers {
				return fmt.Errorf("stage all: resolve conflict markers in %s before staging all changes", change.Path)
			}
		}
	}
	result, commandErr := runGit(ctx, root, "add", "-A")
	if commandErr != nil {
		return c.publishGitError("Could not stage all changes", result, commandErr)
	}
	var preferred []Change
	if selected != nil {
		preferred = append(preferred, Change{Path: selected.Path, Area: Staged})
	}
	for _, change := range changes {
		if selected == nil || change.Path != selected.Path {
			preferred = append(preferred, Change{Path: change.Path, Area: Staged})
		}
	}
	return c.refreshSourceControlNowPreferring(ctx, preferred...)
}

// UnstageAll restores the index from HEAD and leaves working-tree bytes alone.
func (c *Controller) UnstageAll(ctx context.Context) error {
	c.mu.RLock()
	root := c.state.Project.Root
	selected := c.state.Selected
	c.mu.RUnlock()
	if root == "" {
		return fmt.Errorf("unstage all: no Project is open")
	}
	changes, _, err := readSourceControlStatus(ctx, root)
	if err != nil {
		return c.publishGitError("Could not unstage all changes", gitResult{}, err)
	}
	for _, change := range changes {
		c.mu.RLock()
		dirty := c.hasUnsavedLocked(change.Path)
		c.mu.RUnlock()
		if dirty {
			return fmt.Errorf("unstage all: %s has unsaved edits; save or keep editing before unstaging all changes", change.Path)
		}
		if change.Area == Conflicts {
			return fmt.Errorf("unstage all: %s is a conflict path; resolve it in the Merge Editor before unstaging all changes", change.Path)
		}
	}
	if _, headErr := runGit(ctx, root, "rev-parse", "--verify", "HEAD"); headErr == nil {
		result, commandErr := runGit(ctx, root, "reset", "-q")
		if commandErr != nil {
			return c.publishGitError("Could not unstage all changes", result, commandErr)
		}
	} else {
		result, commandErr := runGit(ctx, root, "rm", "-r", "--cached", "-q", "--ignore-unmatch", "--", ".")
		if commandErr != nil {
			return c.publishGitError("Could not unstage all changes", result, commandErr)
		}
	}
	var preferred []Change
	if selected != nil {
		preferred = append(preferred, Change{Path: selected.Path, Area: WorkingTree}, Change{Path: selected.Path, Area: Untracked})
	}
	for _, change := range changes {
		if selected == nil || change.Path != selected.Path {
			preferred = append(preferred, Change{Path: change.Path, Area: WorkingTree}, Change{Path: change.Path, Area: Untracked})
		}
	}
	return c.refreshSourceControlNowPreferring(ctx, preferred...)
}
