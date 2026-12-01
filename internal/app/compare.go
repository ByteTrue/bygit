package app

import (
	"context"
	"fmt"
	"strings"
)

// CompareHistoryCommitWithRef opens a read-only comparison between one commit
// and a branch, tag, remote-tracking ref, or any revision Git can resolve.
func (c *Controller) CompareHistoryCommitWithRef(ctx context.Context, commit, ref string) error {
	return c.compareHistoryCommit(ctx, commit, ref, false)
}

// CompareHistoryCommitWithMergeBase compares one commit with the merge base of
// its history and ref, which is the review baseline for a branch.
func (c *Controller) CompareHistoryCommitWithMergeBase(ctx context.Context, commit, ref string) error {
	return c.compareHistoryCommit(ctx, commit, ref, true)
}

func (c *Controller) compareHistoryCommit(ctx context.Context, commit, ref string, mergeBase bool) error {
	commit, ref = strings.TrimSpace(commit), strings.TrimSpace(ref)
	if commit == "" {
		return fmt.Errorf("compare commits: commit is empty")
	}
	if ref == "" {
		return fmt.Errorf("compare commits: reference is empty")
	}
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root, path := c.state.Project.Root, c.state.HistoryPath
	c.mu.RUnlock()
	if root == "" {
		return fmt.Errorf("compare commits: no Project is open")
	}
	resolvedCommit, err := resolveCommitRevision(ctx, root, commit)
	if err != nil {
		return c.publishHistoryError("Could not compare commits", fmt.Errorf("resolve commit %q: %w", commit, err))
	}
	resolvedRef, err := resolveCommitRevision(ctx, root, ref)
	if err != nil {
		return c.publishHistoryError("Could not compare commits", fmt.Errorf("resolve reference %q: %w", ref, err))
	}
	base := resolvedRef
	if mergeBase {
		result, mergeErr := runGit(ctx, root, "merge-base", resolvedCommit, resolvedRef)
		if mergeErr != nil {
			return c.publishHistoryError("Could not compare commits", fmt.Errorf("find merge base of %q and %q: %w", commit, ref, gitCommandError(result, mergeErr)))
		}
		base = strings.TrimSpace(result.stdout)
		if base == "" {
			return c.publishHistoryError("Could not compare commits", fmt.Errorf("find merge base of %q and %q: Git returned no merge base", commit, ref))
		}
	}
	result, err := readDiffBetween(ctx, root, resolvedCommit, base, base, path, ref)
	if err != nil {
		return c.publishHistoryError("Could not compare commits", fmt.Errorf("compare %q with %q: %w", commit, ref, err))
	}
	result.MergeBase = mergeBase
	c.mu.Lock()
	if root != c.state.Project.Root || c.closed {
		c.mu.Unlock()
		return fmt.Errorf("compare commits: Project changed")
	}
	c.state.CommitDiff = result
	c.state.Blame = nil
	c.state.MultiDiff = nil
	c.state.Version = nil
	c.clearNotificationLocked()
	c.mu.Unlock()
	c.signal()
	return nil
}

func resolveCommitRevision(ctx context.Context, root, revision string) (string, error) {
	result, err := runGit(ctx, root, "rev-parse", "--verify", "--end-of-options", revision+"^{commit}")
	if err != nil {
		return "", gitCommandError(result, err)
	}
	return strings.TrimSpace(result.stdout), nil
}
