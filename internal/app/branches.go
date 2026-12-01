package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Branch describes a local branch and its configured upstream.
type Branch struct {
	Name           string
	Current        bool
	Upstream       string
	UpstreamRemote string
}

// BranchCreateOptions controls whether a new branch also becomes current.
// The zero value matches the source-control default: create and switch.
type BranchCreateOptions struct {
	// StartPoint is a branch, tag, or remote-tracking ref. Empty means HEAD.
	StartPoint string
	// CreateOnly creates the ref without changing HEAD or the worktree.
	CreateOnly bool
}

// CreateBranch creates a local branch and, by default, switches to it.
func (c *Controller) CreateBranch(ctx context.Context, name string, options BranchCreateOptions) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("create branch: branch name is required")
	}
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	canonicalRoot := c.resolvedRoot
	unsaved := c.unsavedPathsLocked()
	external := c.externalChangePathsLocked()
	c.mu.RUnlock()
	if err := ensureNoBranchOperation(ctx, root); err != nil {
		return fmt.Errorf("create branch: %w", err)
	}
	if !options.CreateOnly {
		if len(unsaved) > 0 {
			return fmt.Errorf("create branch: save or discard unsaved changes before switching: %s", strings.Join(unsaved, ", "))
		}
		if len(external) > 0 {
			return fmt.Errorf("create branch: resolve external changes before switching: %s", strings.Join(external, ", "))
		}
	}

	startPoint := strings.TrimSpace(options.StartPoint)
	var args []string
	if options.CreateOnly {
		args = []string{"branch", "--", name}
		if startPoint != "" {
			args = append(args, startPoint)
		}
	} else {
		args = []string{"switch", "--create", name}
		if startPoint != "" {
			args = append(args, "--", startPoint)
		}
	}
	result, err := runGit(ctx, root, args...)
	if err != nil {
		return c.publishGitError("Could not create branch "+name, result, err)
	}
	if !options.CreateOnly {
		if err := c.reloadDocumentsAfterBranchSwitch(root, canonicalRoot); err != nil {
			return err
		}
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return err
	}
	if !options.CreateOnly {
		c.RefreshSourceControl()
	}
	return nil
}

// RenameBranch renames a local branch, including the current branch.
func (c *Controller) RenameBranch(ctx context.Context, oldName, newName string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if err := ensureNoBranchOperation(ctx, root); err != nil {
		return fmt.Errorf("rename branch: %w", err)
	}
	result, err := runGit(ctx, root, "branch", "-m", "--", oldName, newName)
	if err != nil {
		return c.publishGitError("Could not rename branch "+oldName, result, err)
	}
	return c.refreshBranches(ctx, root)
}

// SwitchBranch checks out a local branch and reconciles clean open editors with disk.
func (c *Controller) SwitchBranch(ctx context.Context, name string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	canonicalRoot := c.resolvedRoot
	unsaved := c.unsavedPathsLocked()
	external := c.externalChangePathsLocked()
	c.mu.RUnlock()
	if err := ensureNoBranchOperation(ctx, root); err != nil {
		return fmt.Errorf("switch branch: %w", err)
	}
	if len(unsaved) > 0 {
		return fmt.Errorf("switch branch: save or discard unsaved changes before switching: %s", strings.Join(unsaved, ", "))
	}
	if len(external) > 0 {
		return fmt.Errorf("switch branch: resolve external changes before switching: %s", strings.Join(external, ", "))
	}
	result, err := runGit(ctx, root, "switch", "--", name)
	if err != nil {
		return c.publishGitError("Could not switch to "+name, result, err)
	}
	if err := c.reloadDocumentsAfterBranchSwitch(root, canonicalRoot); err != nil {
		return err
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return err
	}
	c.RefreshSourceControl()
	return nil
}

func (c *Controller) externalChangePathsLocked() []string {
	seen := make(map[string]bool)
	if c.state.Document.ExternalChangePending {
		seen[c.state.Document.Path] = true
	}
	for _, document := range c.state.Documents {
		if document.ExternalChangePending {
			seen[document.Path] = true
		}
	}
	paths := make([]string, 0, len(seen))
	for path := range seen {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

func ensureNoBranchOperation(ctx context.Context, root string) error {
	merge, err := readMergeState(ctx, root)
	if err != nil {
		return err
	}
	if merge.InProgress {
		return fmt.Errorf("merge is in progress; complete or abort the merge before changing branches")
	}
	operation, err := readHistoryOperation(ctx, root)
	if err != nil {
		return err
	}
	if operation != nil {
		return fmt.Errorf("%s is in progress; complete or abort it before changing branches", operation.Kind)
	}
	return nil
}

func (c *Controller) unsavedPathsLocked() []string {
	seen := make(map[string]bool)
	if c.state.Document.Dirty {
		seen[c.state.Document.Path] = true
	}
	for _, document := range c.state.Documents {
		if document.Dirty {
			seen[document.Path] = true
		}
	}
	for key := range c.drafts {
		seen[key.Path] = true
	}
	paths := make([]string, 0, len(seen))
	for path := range seen {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

func (c *Controller) reloadDocumentsAfterBranchSwitch(root, canonicalRoot string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refreshVersion++
	c.documentsAfterBranchSwitchLocked(root, canonicalRoot)
	c.state.History = nil
	c.state.HistoryPath = ""
	c.state.HistoryGraph = nil
	c.state.HistorySelection = ""
	c.state.Version = nil
	c.state.CommitDiff = nil
	c.state.Blame = nil
	c.state.MultiDiff = nil
	c.state.Selected = nil
	c.state.Diff = nil
	c.state.DiffLoading = false
	c.mergeEditorVersion++
	c.state.MergeEditor = nil
	c.state.MergeEditorLoading = false
	return c.saveSessionLocked()
}

func (c *Controller) documentsAfterBranchSwitchLocked(root, canonicalRoot string) {
	documents := make([]Document, 0, len(c.state.Documents))
	var reloadErrors []string
	for _, document := range c.state.Documents {
		path, err := projectFilePath(root, canonicalRoot, document.Path)
		if err != nil {
			delete(c.savedTexts, document.Path)
			reloadErrors = append(reloadErrors, fmt.Sprintf("%s: %v", document.Path, err))
			continue
		}
		loaded, err := readDocument(path, document.Path, true)
		if errors.Is(err, os.ErrNotExist) {
			delete(c.savedTexts, document.Path)
			continue
		}
		if err != nil {
			delete(c.savedTexts, document.Path)
			reloadErrors = append(reloadErrors, fmt.Sprintf("%s: %v", document.Path, err))
			continue
		}
		document.Text = loaded.Text
		document.Kind = loaded.Kind
		document.MediaType = loaded.MediaType
		document.Size = loaded.Size
		document.Name = loaded.Name
		document.Area = WorkingTree
		document.Dirty = false
		document.ExternalChangePending = false
		documents = append(documents, document)
		if document.IsText() {
			c.savedTexts[document.Path] = document.Text
		} else {
			delete(c.savedTexts, document.Path)
		}
	}
	c.state.Documents = documents
	active := Document{}
	for _, document := range documents {
		if document.Path == c.state.Document.Path {
			active = document
		}
	}
	if active.Path == "" && len(documents) > 0 {
		active = documents[len(documents)-1]
	}
	c.savedText = ""
	if active.Path != "" {
		c.savedText = c.savedTexts[active.Path]
	}
	c.setActiveDocumentLocked(active)
	if len(reloadErrors) > 0 {
		c.publishNotificationLocked(&Notification{
			Summary: "Some documents could not be reloaded after switching branches",
			Detail:  strings.Join(reloadErrors, "\n"),
		}, notificationOperation)
	}
}

func (c *Controller) refreshBranches(ctx context.Context, root string) error {
	branches, current, err := readBranches(ctx, root)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Project.Root != root {
		return fmt.Errorf("refresh branches: Project changed")
	}
	c.state.Branches = branches
	c.state.CurrentBranch = current
	c.signalLocked()
	return nil
}

// BranchDeleteConfirmation describes the safe, cancelable deletion request.
type BranchDeleteConfirmation struct {
	Name     string
	Impact   string
	Unmerged bool
	nonce    uint64
}

// RequestDeleteBranch creates a confirmation without changing any Git ref.
func (c *Controller) RequestDeleteBranch(ctx context.Context, name string) (BranchDeleteConfirmation, error) {
	if strings.TrimSpace(name) == "" {
		return BranchDeleteConfirmation{}, fmt.Errorf("delete branch: branch name is required")
	}
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if err := ensureNoBranchOperation(ctx, root); err != nil {
		return BranchDeleteConfirmation{}, fmt.Errorf("delete branch: %w", err)
	}
	branches, _, err := readBranches(ctx, root)
	if err != nil {
		return BranchDeleteConfirmation{}, err
	}
	exists := false
	for _, branch := range branches {
		if branch.Name == name {
			exists = true
			break
		}
	}
	if !exists {
		return BranchDeleteConfirmation{}, fmt.Errorf("delete branch: %s does not exist", name)
	}
	merged, err := branchIsMerged(ctx, root, name)
	if err != nil {
		return BranchDeleteConfirmation{}, err
	}
	var impact string
	if merged {
		impact = fmt.Sprintf("Delete local branch %s. It is fully merged into HEAD, so Git's safe delete keeps its commits reachable. Cancel is the safe default.", name)
	} else {
		impact = fmt.Sprintf("Branch %s is not fully merged into HEAD. Force Delete removes the local branch ref and may leave its unique commits unreachable. Remote branches and other local branches are not changed. Cancel is the safe default.", name)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.branchDeleteNonce++
	confirmation := BranchDeleteConfirmation{
		Name:     name,
		Impact:   impact,
		Unmerged: !merged,
		nonce:    c.branchDeleteNonce,
	}
	c.pendingBranchDelete = &confirmation
	return confirmation, nil
}

func branchIsMerged(ctx context.Context, root, name string) (bool, error) {
	result, err := runGit(ctx, root, "merge-base", "--is-ancestor", "refs/heads/"+name, "HEAD")
	if err == nil {
		return true, nil
	}
	if result.exitCode == 1 {
		return false, nil
	}
	return false, gitCommandError(result, err)
}

// CancelDeleteBranch invalidates the pending confirmation.
func (c *Controller) CancelDeleteBranch() {
	c.mu.Lock()
	c.pendingBranchDelete = nil
	c.mu.Unlock()
}

// ConfirmDeleteBranch deletes after the caller explicitly chooses either the
// safe path or, for an unmerged branch, Force Delete. The confirmation is
// single-use even when the requested force is rejected.
func (c *Controller) ConfirmDeleteBranch(ctx context.Context, confirmation BranchDeleteConfirmation, force bool) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingBranchDelete
	if pending == nil || pending.nonce != confirmation.nonce || pending.Name != confirmation.Name {
		c.mu.Unlock()
		return fmt.Errorf("delete branch: confirmation is no longer pending")
	}
	root := c.state.Project.Root
	c.mu.Unlock()
	if err := ensureNoBranchOperation(ctx, root); err != nil {
		return fmt.Errorf("delete branch: %w", err)
	}
	c.mu.Lock()
	pending = c.pendingBranchDelete
	if pending == nil || pending.nonce != confirmation.nonce || pending.Name != confirmation.Name {
		c.mu.Unlock()
		return fmt.Errorf("delete branch: confirmation is no longer pending")
	}
	c.pendingBranchDelete = nil
	c.mu.Unlock()
	if pending.Unmerged && !force {
		return fmt.Errorf("delete branch: %s is not fully merged; Force Delete requires explicit confirmation", pending.Name)
	}
	deleteFlag := "-d"
	if force {
		deleteFlag = "-D"
	}
	result, err := runGit(ctx, root, "branch", deleteFlag, "--", pending.Name)
	if err != nil {
		return c.publishGitError("Could not delete branch "+pending.Name, result, err)
	}
	return c.refreshBranches(ctx, root)
}

func readBranches(ctx context.Context, root string) ([]Branch, string, error) {
	result, err := runGit(ctx, root, "for-each-ref", "--format=%(HEAD)%00%(refname:short)%00%(upstream:short)%00%(upstream:remotename)", "refs/heads")
	if err != nil {
		return nil, "", gitCommandError(result, err)
	}
	var branches []Branch
	current := ""
	for _, line := range strings.Split(strings.TrimSuffix(result.stdout, "\n"), "\n") {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\x00")
		if len(parts) != 4 {
			return nil, "", fmt.Errorf("parse Git branches: malformed record %q", line)
		}
		branch := Branch{Name: parts[1], Current: parts[0] == "*", Upstream: parts[2], UpstreamRemote: parts[3]}
		if branch.Current {
			current = branch.Name
		}
		branches = append(branches, branch)
	}
	return branches, current, nil
}
