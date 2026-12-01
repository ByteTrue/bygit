package app

import (
	"context"
	"fmt"
	"strings"
)

// CommitOptions selects the system Git commit behavior requested by the user.
type CommitOptions struct {
	Message  string
	Amend    bool
	NoVerify bool
	All      bool
	Empty    bool
	SignOff  bool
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
	if options.All {
		args = append(args, "--all")
	}
	if options.Empty {
		args = append(args, "--allow-empty")
	}
	if options.SignOff {
		args = append(args, "--signoff")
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

// UndoCommitConfirmation describes a merge commit undo before any ref moves.
type UndoCommitConfirmation struct {
	Head   string
	Merge  bool
	Impact string
	nonce  uint64
}

// RequestUndoCommit inspects HEAD and never changes Git. A merge commit needs
// the returned confirmation because undoing it removes the recorded merge result.
func (c *Controller) RequestUndoCommit(ctx context.Context) (UndoCommitConfirmation, error) {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	parents, err := runGit(ctx, root, "rev-list", "--parents", "-n", "1", "HEAD")
	if err != nil {
		return UndoCommitConfirmation{}, gitCommandError(parents, err)
	}
	fields := strings.Fields(parents.stdout)
	if len(fields) == 0 {
		return UndoCommitConfirmation{}, fmt.Errorf("undo commit: HEAD does not point to a commit")
	}
	confirmation := UndoCommitConfirmation{Head: fields[0], Merge: len(fields) > 2}
	if !confirmation.Merge {
		return confirmation, nil
	}
	confirmation.Impact = fmt.Sprintf("Undo merge commit %s and remove the merge result from the branch. The merged contents stay staged; they will no longer be part of the branch history. This cannot be undone.", shortHash(fields[0]))
	c.mu.Lock()
	c.undoCommitNonce++
	confirmation.nonce = c.undoCommitNonce
	c.pendingUndoCommit = &confirmation
	c.mu.Unlock()
	return confirmation, nil
}

// CancelUndoCommit invalidates the pending merge undo confirmation.
func (c *Controller) CancelUndoCommit() {
	c.mu.Lock()
	c.pendingUndoCommit = nil
	c.mu.Unlock()
}

// ConfirmUndoCommit performs exactly the confirmed merge undo if HEAD still matches.
func (c *Controller) ConfirmUndoCommit(ctx context.Context, confirmation UndoCommitConfirmation) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingUndoCommit
	if pending == nil || pending.nonce != confirmation.nonce || pending.Head != confirmation.Head || !pending.Merge || !confirmation.Merge {
		c.mu.Unlock()
		return fmt.Errorf("undo merge commit: confirmation is no longer pending")
	}
	c.pendingUndoCommit = nil
	c.mu.Unlock()
	return c.undoCommitNow(ctx, confirmation.Head, true)
}

// UndoCommit soft-resets the latest commit, keeping its contents in the index.
// Like VS Code, undoing the repository's first commit removes HEAD and unstages
// everything, leaving the files untracked in the working tree. Undoing a merge
// commit requires RequestUndoCommit and ConfirmUndoCommit first.
func (c *Controller) UndoCommit(ctx context.Context) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	return c.undoCommitNow(ctx, "", false)
}

func (c *Controller) undoCommitNow(ctx context.Context, expectedHead string, allowMerge bool) error {
	c.mu.RLock()
	root := c.state.Project.Root
	var preferred *Change
	if c.state.Selected != nil {
		preferred = &Change{Path: c.state.Selected.Path, Area: Staged}
	}
	c.mu.RUnlock()
	parents, err := runGit(ctx, root, "rev-list", "--parents", "-n", "1", "HEAD")
	if err != nil {
		return c.publishGitError("Could not undo commit", parents, err)
	}
	fields := strings.Fields(parents.stdout)
	if len(fields) == 0 {
		return c.publishGitError("Could not undo commit", parents, fmt.Errorf("HEAD does not point to a commit"))
	}
	if expectedHead != "" && fields[0] != expectedHead {
		return fmt.Errorf("undo merge commit: HEAD changed since the confirmation was requested")
	}
	if len(fields) > 2 && !allowMerge {
		return fmt.Errorf("undo merge commit: undoing a merge commit removes the merge result; request and confirm a merge undo confirmation first")
	}
	var result gitResult
	if len(fields) == 1 {
		result, err = runGit(ctx, root, "update-ref", "-d", "HEAD")
		if err == nil {
			var unstaged gitResult
			unstaged, err = runGit(ctx, root, "reset", "-q")
			result.command += "\n" + unstaged.command
			result.stdout += unstaged.stdout
			result.stderr += unstaged.stderr
		}
	} else {
		result, err = runGit(ctx, root, "reset", "--soft", "HEAD~1")
	}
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

func shortHash(hash string) string {
	if len(hash) > 8 {
		return hash[:8]
	}
	return hash
}
