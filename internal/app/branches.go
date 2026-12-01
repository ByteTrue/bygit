package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

// CreateBranch creates a local branch at HEAD without switching branches.
func (c *Controller) CreateBranch(ctx context.Context, name string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	result, err := runGit(ctx, root, "branch", "--", name)
	if err != nil {
		return c.publishGitError("Could not create branch "+name, result, err)
	}
	return c.refreshBranches(ctx, root)
}

// RenameBranch renames a local branch, including the current branch.
func (c *Controller) RenameBranch(ctx context.Context, oldName, newName string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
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
	c.mu.RUnlock()
	if len(unsaved) > 0 {
		return fmt.Errorf("switch branch: save or discard unsaved changes before switching: %s", strings.Join(unsaved, ", "))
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
		contents, err := readProjectFile(root, canonicalRoot, document.Path)
		if errors.Is(err, os.ErrNotExist) {
			delete(c.savedTexts, document.Path)
			continue
		}
		if err != nil {
			delete(c.savedTexts, document.Path)
			reloadErrors = append(reloadErrors, fmt.Sprintf("%s: %v", document.Path, err))
			continue
		}
		document.Text = string(contents)
		document.Name = filepath.Base(document.Path)
		document.Area = WorkingTree
		document.Dirty = false
		document.ExternalChangePending = false
		documents = append(documents, document)
		c.savedTexts[document.Path] = document.Text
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
	Name   string
	Impact string
	nonce  uint64
}

// RequestDeleteBranch creates a confirmation without changing any Git ref.
func (c *Controller) RequestDeleteBranch(name string) (BranchDeleteConfirmation, error) {
	if strings.TrimSpace(name) == "" {
		return BranchDeleteConfirmation{}, fmt.Errorf("delete branch: branch name is required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.branchDeleteNonce++
	confirmation := BranchDeleteConfirmation{
		Name:   name,
		Impact: fmt.Sprintf("Delete local branch %s only if it is fully merged. Cancel is the safe default; unmerged work will not be deleted.", name),
		nonce:  c.branchDeleteNonce,
	}
	c.pendingBranchDelete = &confirmation
	return confirmation, nil
}

// CancelDeleteBranch invalidates the pending confirmation.
func (c *Controller) CancelDeleteBranch() {
	c.mu.Lock()
	c.pendingBranchDelete = nil
	c.mu.Unlock()
}

// ConfirmDeleteBranch uses Git's safe -d check, never forced deletion.
func (c *Controller) ConfirmDeleteBranch(ctx context.Context, confirmation BranchDeleteConfirmation) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingBranchDelete
	if pending == nil || pending.nonce != confirmation.nonce || pending.Name != confirmation.Name {
		c.mu.Unlock()
		return fmt.Errorf("delete branch: confirmation is no longer pending")
	}
	c.pendingBranchDelete = nil
	root := c.state.Project.Root
	c.mu.Unlock()
	result, err := runGit(ctx, root, "branch", "-d", "--", confirmation.Name)
	if err != nil {
		return c.publishGitError("Could not delete branch "+confirmation.Name, result, err)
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
