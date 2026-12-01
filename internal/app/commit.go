package app

import (
	"context"
	"strings"
)

// CommitOptions selects the system Git commit behavior requested by the user.
type CommitOptions struct {
	Message  string
	Amend    bool
	NoVerify bool
}

// Commit creates a commit from the real Git index and refreshes Source Control.
func (c *Controller) Commit(ctx context.Context, options CommitOptions) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	var preferred *Change
	if c.state.Selected != nil {
		preferred = &Change{Path: c.state.Selected.Path, Area: WorkingTree}
	}
	c.mu.RUnlock()
	args := []string{"commit", "-m", options.Message}
	if options.Amend {
		args = append(args, "--amend")
	}
	if options.NoVerify {
		args = append(args, "--no-verify")
	}
	result, err := runGit(ctx, root, args...)
	if err != nil {
		return c.publishGitError("Could not create commit", result, err)
	}
	if err := c.refreshSourceControlNow(ctx, preferred); err != nil {
		return err
	}
	summary := "Commit created"
	if options.Amend {
		summary = "Commit amended"
	}
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{
		Summary: summary,
		Detail:  strings.TrimSpace(result.command + "\n" + result.stdout + result.stderr),
		Success: true,
	}, notificationOperation)
	c.mu.Unlock()
	c.signal()
	return nil
}

// UndoCommit soft-resets the latest commit, keeping its contents in the index.
func (c *Controller) UndoCommit(ctx context.Context) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	var preferred *Change
	if c.state.Selected != nil {
		preferred = &Change{Path: c.state.Selected.Path, Area: Staged}
	}
	c.mu.RUnlock()
	result, err := runGit(ctx, root, "reset", "--soft", "HEAD~1")
	if err != nil {
		return c.publishGitError("Could not undo commit", result, err)
	}
	if err := c.refreshSourceControlNow(ctx, preferred); err != nil {
		return err
	}
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{
		Summary: "Commit undone",
		Detail:  strings.TrimSpace(result.command + "\n" + result.stdout + result.stderr),
		Success: true,
	}, notificationOperation)
	c.mu.Unlock()
	c.signal()
	return nil
}
