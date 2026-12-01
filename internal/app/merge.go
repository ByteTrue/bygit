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
	// AwaitingCommit is true when MERGE_HEAD exists and every conflict is
	// staged. The merge then finishes only through an explicit commit or
	// ContinueMerge.
	AwaitingCommit bool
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
	c.CancelContinueMerge()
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
	remaining, err := unmergedPaths(ctx, root)
	if err != nil {
		return MergeState{}, err
	}
	return MergeState{InProgress: true, Head: strings.TrimSpace(string(contents)), AwaitingCommit: len(remaining) == 0}, nil
}

// MergeFinishConfirmation binds the explicit finish action to one merge head.
// The default-safe UI shows it as a cancelable confirmation, and the nonce is
// consumed by a single ContinueMerge call.
type MergeFinishConfirmation struct {
	Head   string
	Impact string
	root   string
	nonce  uint64
}

// RequestContinueMerge creates a cancelable, default-safe confirmation for the
// in-progress merge. It does not change Git.
func (c *Controller) RequestContinueMerge() (MergeFinishConfirmation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return MergeFinishConfirmation{}, fmt.Errorf("continue merge: controller is closed")
	}
	if !c.state.Merge.InProgress {
		return MergeFinishConfirmation{}, fmt.Errorf("continue merge: no merge is in progress")
	}
	c.mergeFinishNonce++
	confirmation := MergeFinishConfirmation{
		Head:   c.state.Merge.Head,
		Impact: "Finish the merge and create the merge commit from the staged resolutions.",
		root:   c.state.Project.Root,
		nonce:  c.mergeFinishNonce,
	}
	c.pendingMergeFinish = &confirmation
	return confirmation, nil
}

// CancelContinueMerge discards the pending finish confirmation.
func (c *Controller) CancelContinueMerge() {
	c.mu.Lock()
	c.pendingMergeFinish = nil
	c.mu.Unlock()
}

func (c *Controller) clearPendingMergeFinish(nonce uint64) {
	c.mu.Lock()
	if c.pendingMergeFinish != nil && c.pendingMergeFinish.nonce == nonce {
		c.pendingMergeFinish = nil
	}
	c.mu.Unlock()
}

// ContinueMerge commits saved, staged conflict resolutions with Git's merge
// message after the caller confirms the exact merge head.
func (c *Controller) ContinueMerge(ctx context.Context, confirmation MergeFinishConfirmation) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingMergeFinish
	if pending == nil || pending.nonce != confirmation.nonce || pending.Head != confirmation.Head || pending.root != confirmation.root {
		c.mu.Unlock()
		return fmt.Errorf("continue merge: confirmation is no longer pending")
	}
	root := c.state.Project.Root
	canonicalRoot := c.resolvedRoot
	unsaved := c.unsavedPathsLocked()
	c.mu.Unlock()
	if root != confirmation.root {
		c.clearPendingMergeFinish(confirmation.nonce)
		return fmt.Errorf("continue merge: the Project changed; request a new confirmation")
	}
	mergeState, err := readMergeState(ctx, root)
	if err != nil {
		return err
	}
	if !mergeState.InProgress || mergeState.Head != confirmation.Head {
		c.clearPendingMergeFinish(confirmation.nonce)
		if !mergeState.InProgress {
			return fmt.Errorf("continue merge: no merge is in progress")
		}
		return fmt.Errorf("continue merge: the merge changed; request a new confirmation")
	}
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
	c.mu.Lock()
	if c.pendingMergeFinish == nil || c.pendingMergeFinish.nonce != confirmation.nonce {
		c.mu.Unlock()
		return fmt.Errorf("continue merge: confirmation is no longer pending")
	}
	c.pendingMergeFinish = nil
	c.mu.Unlock()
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
	c.CancelContinueMerge()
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
