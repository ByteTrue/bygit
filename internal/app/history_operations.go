package app

import (
	"context"
	"fmt"
	"strings"
)

// CherryPick applies one existing commit to the current branch.
func (c *Controller) CherryPick(ctx context.Context, revision string) error {
	return c.runHistoryOperation(ctx, "Could not cherry-pick "+revision, "cherry-pick", "--", revision)
}

// ContinueCherryPick commits resolved conflicts and finishes the current cherry-pick.
func (c *Controller) ContinueCherryPick(ctx context.Context) error {
	return c.runHistoryOperation(ctx, "Could not continue cherry-pick", "cherry-pick", "--continue")
}

// SkipCherryPick omits the paused commit and finishes this single-commit cherry-pick.
func (c *Controller) SkipCherryPick(ctx context.Context) error {
	return c.runHistoryOperation(ctx, "Could not skip cherry-pick", "cherry-pick", "--skip")
}

// AbortCherryPick returns to the state recorded before the cherry-pick started.
func (c *Controller) AbortCherryPick(ctx context.Context) error {
	return c.runHistoryOperation(ctx, "Could not abort cherry-pick", "cherry-pick", "--abort")
}

// RebaseConfirmation describes the history rewrite before any ref changes.
type RebaseConfirmation struct {
	Target string
	Impact string
	nonce  uint64
	root   string
}

// RequestRebase creates a cancelable confirmation without changing Git state.
func (c *Controller) RequestRebase(target string) (RebaseConfirmation, error) {
	if strings.TrimSpace(target) == "" {
		return RebaseConfirmation{}, fmt.Errorf("rebase: target is required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Project.Root == "" {
		return RebaseConfirmation{}, ErrNoProject
	}
	c.rebaseNonce++
	confirmation := RebaseConfirmation{
		Target: target,
		Impact: fmt.Sprintf("Rebase the current branch onto %s. This will rewrite replayed commit IDs. Cancel is the safe default.", target),
		nonce:  c.rebaseNonce,
		root:   c.state.Project.Root,
	}
	c.pendingRebase = &confirmation
	return confirmation, nil
}

// CancelRebase invalidates the pending confirmation without changing Git state.
func (c *Controller) CancelRebase() {
	c.mu.Lock()
	c.pendingRebase = nil
	c.mu.Unlock()
}

// ConfirmRebase performs only the most recently requested, still-pending rebase.
func (c *Controller) ConfirmRebase(ctx context.Context, confirmation RebaseConfirmation) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingRebase
	if pending == nil || pending.nonce != confirmation.nonce || pending.Target != confirmation.Target || pending.root != confirmation.root || c.state.Project.Root != confirmation.root {
		c.mu.Unlock()
		return fmt.Errorf("rebase: confirmation is no longer pending")
	}
	c.pendingRebase = nil
	c.mu.Unlock()
	return c.runHistoryOperationLocked(ctx, "Could not rebase onto "+confirmation.Target, "rebase", "--", confirmation.Target)
}

// ContinueRebase commits resolved conflicts and resumes the paused rebase.
func (c *Controller) ContinueRebase(ctx context.Context) error {
	return c.runHistoryOperation(ctx, "Could not continue rebase", "rebase", "--continue")
}

// SkipRebase omits the paused commit and resumes the rebase.
func (c *Controller) SkipRebase(ctx context.Context) error {
	return c.runHistoryOperation(ctx, "Could not skip rebase", "rebase", "--skip")
}

// AbortRebase returns to the branch state recorded before the rebase started.
func (c *Controller) AbortRebase(ctx context.Context) error {
	return c.runHistoryOperation(ctx, "Could not abort rebase", "rebase", "--abort")
}

func (c *Controller) runHistoryOperation(ctx context.Context, summary string, args ...string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	return c.runHistoryOperationLocked(ctx, summary, args...)
}

func (c *Controller) runHistoryOperationLocked(ctx context.Context, summary string, args ...string) error {
	c.mu.RLock()
	root := c.state.Project.Root
	canonicalRoot := c.resolvedRoot
	unsaved := c.unsavedPathsLocked()
	c.mu.RUnlock()
	if root == "" {
		return ErrNoProject
	}
	if len(unsaved) > 0 {
		return fmt.Errorf("history operation: save or discard unsaved changes before continuing: %s", strings.Join(unsaved, ", "))
	}
	// Force a no-op editor so continue never blocks on an interactive editor,
	// even when the user's environment sets GIT_EDITOR or EDITOR.
	result, commandErr := runGitInputEnv(ctx, root, "", []string{"GIT_EDITOR=true"}, args...)
	if err := c.reloadDocumentsAfterBranchSwitch(root, canonicalRoot); err != nil {
		return err
	}
	if err := c.refreshSourceControlNow(ctx, nil); err != nil {
		return err
	}
	if commandErr == nil {
		if err := c.refreshBranches(ctx, root); err != nil {
			return err
		}
	}
	if commandErr != nil {
		return c.publishGitError(summary, result, commandErr)
	}
	return nil
}
