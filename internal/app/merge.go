package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MergeState describes an unresolved system Git merge.
type MergeState struct {
	InProgress bool
	Head       string
}

// MergeOptions selects the system Git merge behavior requested by the user.
type MergeOptions struct {
	FastForwardOnly bool
	NoFastForward   bool
	Squash          bool
	NoVerify        bool
}

// Merge merges a revision into the current branch and reconciles open editors.
func (c *Controller) Merge(ctx context.Context, revision string, options MergeOptions) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	canonicalRoot := c.resolvedRoot
	unsaved := c.unsavedPathsLocked()
	c.mu.RUnlock()
	if len(unsaved) > 0 {
		return fmt.Errorf("merge: save or discard unsaved changes before merging: %s", strings.Join(unsaved, ", "))
	}
	args := []string{"merge", "--no-edit"}
	if options.FastForwardOnly {
		args = append(args, "--ff-only")
	}
	if options.NoFastForward {
		args = append(args, "--no-ff")
	}
	if options.Squash {
		args = append(args, "--squash")
	}
	if options.NoVerify {
		args = append(args, "--no-verify")
	}
	args = append(args, "--", revision)
	result, err := runGit(ctx, root, args...)
	if err != nil {
		if reloadErr := c.reloadDocumentsAfterBranchSwitch(root, canonicalRoot); reloadErr != nil {
			return reloadErr
		}
		if refreshErr := c.refreshSourceControlNow(ctx, nil); refreshErr != nil {
			return refreshErr
		}
		return c.publishGitError("Could not merge "+revision, result, err)
	}
	if err := c.reloadDocumentsAfterBranchSwitch(root, canonicalRoot); err != nil {
		return err
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return err
	}
	if err := c.refreshSourceControlNow(ctx, nil); err != nil {
		return err
	}
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{
		Summary: "Merge completed",
		Detail:  strings.TrimSpace(result.command + "\n" + result.stdout + result.stderr),
		Success: true,
	}, notificationOperation)
	c.signalLocked()
	c.mu.Unlock()
	return nil
}

func readMergeState(ctx context.Context, root string) (MergeState, error) {
	result, err := runGit(ctx, root, "rev-parse", "--git-path", "MERGE_HEAD")
	if err != nil {
		return MergeState{}, gitCommandError(result, err)
	}
	path := strings.TrimSpace(result.stdout)
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	contents, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return MergeState{}, nil
	}
	if err != nil {
		return MergeState{}, err
	}
	return MergeState{InProgress: true, Head: strings.TrimSpace(string(contents))}, nil
}

// ContinueMerge commits saved, staged conflict resolutions with Git's merge message.
func (c *Controller) ContinueMerge(ctx context.Context) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	canonicalRoot := c.resolvedRoot
	unsaved := c.unsavedPathsLocked()
	c.mu.RUnlock()
	if len(unsaved) > 0 {
		return fmt.Errorf("continue merge: save or discard unsaved changes before continuing: %s", strings.Join(unsaved, ", "))
	}
	remaining, err := unmergedPaths(ctx, root)
	if err != nil {
		return err
	}
	if len(remaining) > 0 {
		return fmt.Errorf("continue merge: resolve and stage conflicted files first: %s", strings.Join(remaining, ", "))
	}
	result, err := runGitInputEnv(ctx, root, "", []string{"GIT_EDITOR=true"}, "merge", "--continue")
	if err != nil {
		if refreshErr := c.refreshSourceControlNow(ctx, nil); refreshErr != nil {
			return refreshErr
		}
		return c.publishGitError("Could not continue merge", result, err)
	}
	if err := c.reloadDocumentsAfterBranchSwitch(root, canonicalRoot); err != nil {
		return err
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return err
	}
	if err := c.refreshSourceControlNow(ctx, nil); err != nil {
		return err
	}
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{
		Summary: "Merge completed",
		Detail:  strings.TrimSpace(result.command + "\n" + result.stdout + result.stderr),
		Success: true,
	}, notificationOperation)
	c.signalLocked()
	c.mu.Unlock()
	return nil
}

// AbortMerge asks Git to restore the pre-merge HEAD and index.
func (c *Controller) AbortMerge(ctx context.Context) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	canonicalRoot := c.resolvedRoot
	unsaved := c.unsavedPathsLocked()
	c.mu.RUnlock()
	if len(unsaved) > 0 {
		return fmt.Errorf("abort merge: save or discard unsaved changes before aborting: %s", strings.Join(unsaved, ", "))
	}
	result, err := runGit(ctx, root, "merge", "--abort")
	if err != nil {
		if refreshErr := c.refreshSourceControlNow(ctx, nil); refreshErr != nil {
			return refreshErr
		}
		return c.publishGitError("Could not abort merge", result, err)
	}
	if err := c.reloadDocumentsAfterBranchSwitch(root, canonicalRoot); err != nil {
		return err
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return err
	}
	if err := c.refreshSourceControlNow(ctx, nil); err != nil {
		return err
	}
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{
		Summary: "Merge aborted",
		Detail:  strings.TrimSpace(result.command + "\n" + result.stdout + result.stderr),
		Success: true,
	}, notificationOperation)
	c.signalLocked()
	c.mu.Unlock()
	return nil
}
