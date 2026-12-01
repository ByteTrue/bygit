package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Worktree describes one checkout registered with the Project's repository.
// A window still has exactly one root Project: worktrees are metadata and
// separate Project windows, never additional roots inside this window.
type Worktree struct {
	Path        string
	Head        string
	Branch      string
	Detached    bool
	Locked      bool
	LockReason  string
	Prunable    bool
	PruneReason string
	Main        bool
	Current     bool
	Dirty       bool
	Missing     bool
	Bare        bool
	StatusError string
}

// ListWorktrees reads the repository's worktree metadata and checks each
// checkout independently. It never changes Git state.
func (c *Controller) ListWorktrees(ctx context.Context) ([]Worktree, error) {
	project := c.Snapshot().Project
	if project.Root == "" {
		return nil, ErrNoProject
	}
	if !project.IsRepository() {
		return nil, ErrNotRepository
	}
	return readWorktrees(ctx, project.RepositoryRoot, c.currentRoot())
}

func (c *Controller) currentRoot() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.resolvedRoot != "" {
		return c.resolvedRoot
	}
	return c.state.Project.Root
}

func readWorktrees(ctx context.Context, repositoryRoot, currentRoot string) ([]Worktree, error) {
	result, err := runGit(ctx, repositoryRoot, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	worktrees, err := parseWorktreeList(result.stdout)
	if err != nil {
		return nil, err
	}
	for i := range worktrees {
		worktree := &worktrees[i]
		worktree.Current = sameDirectory(worktree.Path, currentRoot)
		if worktree.Bare {
			continue
		}
		info, statErr := os.Stat(worktree.Path)
		if statErr != nil {
			if errors.Is(statErr, fs.ErrNotExist) {
				worktree.Missing = true
				continue
			}
			worktree.StatusError = statErr.Error()
			continue
		}
		if !info.IsDir() {
			worktree.Missing = true
			continue
		}
		if worktree.Prunable {
			continue
		}
		status, statusErr := runGit(ctx, worktree.Path, "status", "--porcelain=v1", "-z", "--untracked-files=all")
		if statusErr != nil {
			worktree.StatusError = gitCommandError(status, statusErr).Error()
			continue
		}
		worktree.Dirty = strings.TrimRight(status.stdout, "\x00") != ""
	}
	return worktrees, nil
}

func parseWorktreeList(output string) ([]Worktree, error) {
	var worktrees []Worktree
	for _, field := range strings.Split(output, "\x00") {
		if field == "" {
			continue
		}
		switch {
		case strings.HasPrefix(field, "worktree "):
			worktrees = append(worktrees, Worktree{Path: strings.TrimPrefix(field, "worktree ")})
		case len(worktrees) == 0:
			return nil, fmt.Errorf("parse Git worktrees: record before worktree path: %q", field)
		case field == "bare":
			worktrees[len(worktrees)-1].Bare = true
		case field == "detached":
			worktrees[len(worktrees)-1].Detached = true
		case field == "locked":
			worktrees[len(worktrees)-1].Locked = true
		case strings.HasPrefix(field, "locked "):
			last := &worktrees[len(worktrees)-1]
			last.Locked = true
			last.LockReason = strings.TrimPrefix(field, "locked ")
		case field == "prunable":
			worktrees[len(worktrees)-1].Prunable = true
		case strings.HasPrefix(field, "prunable "):
			last := &worktrees[len(worktrees)-1]
			last.Prunable = true
			last.PruneReason = strings.TrimPrefix(field, "prunable ")
		case strings.HasPrefix(field, "HEAD "):
			worktrees[len(worktrees)-1].Head = strings.TrimPrefix(field, "HEAD ")
		case strings.HasPrefix(field, "branch "):
			last := &worktrees[len(worktrees)-1]
			last.Branch = strings.TrimPrefix(strings.TrimPrefix(field, "branch "), "refs/heads/")
		}
	}
	if len(worktrees) > 0 {
		worktrees[0].Main = true
	}
	return worktrees, nil
}

// AddWorktree creates a linked checkout for an existing local branch and
// returns its fresh metadata. The current window keeps its one root Project.
func (c *Controller) AddWorktree(ctx context.Context, path, branch string) (Worktree, error) {
	c.opMu.Lock()
	defer c.opMu.Unlock()

	project := c.Snapshot().Project
	if project.Root == "" {
		return Worktree{}, ErrNoProject
	}
	if !project.IsRepository() {
		return Worktree{}, ErrNotRepository
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return Worktree{}, fmt.Errorf("add worktree: path is required")
	}
	if !filepath.IsAbs(path) {
		return Worktree{}, fmt.Errorf("add worktree: path %q must be absolute", path)
	}
	target := filepath.Clean(path)
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return Worktree{}, fmt.Errorf("add worktree: branch is required")
	}
	if strings.HasPrefix(branch, "refs/heads/") {
		branch = strings.TrimPrefix(branch, "refs/heads/")
	}
	if branch == "" || strings.HasPrefix(branch, "refs/") || strings.HasPrefix(branch, "-") {
		return Worktree{}, fmt.Errorf("add worktree: %q is not a local branch name", branch)
	}
	if _, err := os.Lstat(target); err == nil {
		return Worktree{}, fmt.Errorf("add worktree: %s already exists", target)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return Worktree{}, fmt.Errorf("add worktree: inspect %s: %w", target, err)
	}
	parent := filepath.Dir(target)
	parentInfo, err := os.Stat(parent)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Worktree{}, fmt.Errorf("add worktree: parent directory %s does not exist", parent)
		}
		return Worktree{}, fmt.Errorf("add worktree: inspect parent %s: %w", parent, err)
	}
	if !parentInfo.IsDir() {
		return Worktree{}, fmt.Errorf("add worktree: parent %s is not a directory", parent)
	}
	resolvedParent, err := filepath.EvalSymlinks(parent)
	if err != nil {
		return Worktree{}, fmt.Errorf("add worktree: resolve parent %s: %w", parent, err)
	}
	canonicalTarget := filepath.Join(resolvedParent, filepath.Base(target))
	root := c.currentRoot()
	if pathWithin(root, canonicalTarget) || pathWithin(project.Root, canonicalTarget) {
		return Worktree{}, fmt.Errorf("add worktree: %s is inside the current Project", target)
	}
	if out, err := runGit(ctx, project.RepositoryRoot, "show-ref", "--verify", "--quiet", "refs/heads/"+branch); err != nil {
		_ = out
		return Worktree{}, fmt.Errorf("add worktree: local branch %q does not exist", branch)
	}
	result, err := runGit(ctx, project.RepositoryRoot, "worktree", "add", "--", target, branch)
	if err != nil {
		return Worktree{}, c.publishGitError("Could not add worktree at "+target, result, err)
	}
	worktrees, err := readWorktrees(ctx, project.RepositoryRoot, root)
	if err != nil {
		return Worktree{}, err
	}
	for _, worktree := range worktrees {
		if sameDirectory(worktree.Path, target) {
			return worktree, nil
		}
	}
	return Worktree{}, fmt.Errorf("add worktree: Git did not register %s", target)
}

// WorktreeRemoveConfirmation describes a safe, cancelable removal request.
// Force is only set by RequestForceRemoveWorktree: it permanently discards the
// checkout's uncommitted changes, while the branch and its commits remain.
type WorktreeRemoveConfirmation struct {
	Path   string
	Branch string
	Impact string
	Force  bool
	nonce  uint64
	head   string
	status string
}

// RequestRemoveWorktree validates eligibility without changing any worktree.
func (c *Controller) RequestRemoveWorktree(ctx context.Context, path string) (WorktreeRemoveConfirmation, error) {
	return c.requestWorktreeRemoval(ctx, path, false)
}

// RequestForceRemoveWorktree validates an explicit force-removal request. It
// only accepts a dirty linked worktree; current, main, locked, missing,
// prunable, and unreadable worktrees keep their existing refusal rules.
func (c *Controller) RequestForceRemoveWorktree(ctx context.Context, path string) (WorktreeRemoveConfirmation, error) {
	return c.requestWorktreeRemoval(ctx, path, true)
}

func (c *Controller) requestWorktreeRemoval(ctx context.Context, path string, force bool) (WorktreeRemoveConfirmation, error) {
	project := c.Snapshot().Project
	if project.Root == "" {
		return WorktreeRemoveConfirmation{}, ErrNoProject
	}
	if !project.IsRepository() {
		return WorktreeRemoveConfirmation{}, ErrNotRepository
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return WorktreeRemoveConfirmation{}, fmt.Errorf("remove worktree: path is required")
	}
	if !filepath.IsAbs(path) {
		return WorktreeRemoveConfirmation{}, fmt.Errorf("remove worktree: path %q must be absolute", path)
	}
	target := filepath.Clean(path)
	worktrees, err := readWorktrees(ctx, project.RepositoryRoot, c.currentRoot())
	if err != nil {
		return WorktreeRemoveConfirmation{}, err
	}
	worktree, err := findWorktree(worktrees, target)
	if err != nil {
		return WorktreeRemoveConfirmation{}, err
	}
	var impact string
	var status string
	if force {
		if err := worktreeForceRemovalError(worktree); err != nil {
			return WorktreeRemoveConfirmation{}, err
		}
		if !worktree.Dirty {
			return WorktreeRemoveConfirmation{}, fmt.Errorf("remove worktree: %s has no uncommitted changes; remove it without force", worktree.Path)
		}
		status, err = worktreeStatusFingerprint(ctx, worktree.Path)
		if err != nil {
			return WorktreeRemoveConfirmation{}, err
		}
		impact = forceRemovalImpact(worktree, status)
	} else {
		if err := worktreeRemovalError(worktree); err != nil {
			return WorktreeRemoveConfirmation{}, err
		}
		impact = fmt.Sprintf("Remove the worktree at %s. The branch %s and its commits are kept. Cancel is the safe default; uncommitted files are protected by Git.", worktree.Path, displayBranch(worktree.Branch))
	}
	c.mu.Lock()
	c.worktreeRemoveNonce++
	confirmation := WorktreeRemoveConfirmation{
		Path:   worktree.Path,
		Branch: worktree.Branch,
		Impact: impact,
		Force:  force,
		nonce:  c.worktreeRemoveNonce,
		head:   worktree.Head,
		status: status,
	}
	c.pendingWorktreeRemove = &confirmation
	c.mu.Unlock()
	return confirmation, nil
}

func worktreeStatusFingerprint(ctx context.Context, path string) (string, error) {
	result, err := runGit(ctx, path, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return "", fmt.Errorf("remove worktree: could not inspect %s: %s", path, gitCommandError(result, err))
	}
	return result.stdout, nil
}

func forceRemovalImpact(worktree *Worktree, status string) string {
	changes, err := parseGitStatus(status)
	var paths []string
	if err == nil {
		seen := make(map[string]bool)
		for _, change := range changes {
			for _, path := range []string{change.Path, change.OldPath} {
				if path != "" && !seen[path] {
					seen[path] = true
					paths = append(paths, path)
				}
			}
		}
	}
	sort.Strings(paths)
	const maxListed = 12
	listed := paths
	more := 0
	if len(listed) > maxListed {
		more = len(listed) - maxListed
		listed = listed[:maxListed]
	}
	fileList := strings.Join(listed, ", ")
	if more > 0 {
		fileList += fmt.Sprintf(", and %d more", more)
	}
	if fileList == "" {
		fileList = "(Git could not list the individual paths)"
	}
	return fmt.Sprintf("Force remove the worktree at %s and permanently discard its uncommitted changes to: %s. The branch %s and its commits are kept. Force removal cannot be undone. Cancel is the safe default.", worktree.Path, fileList, displayBranch(worktree.Branch))
}

func displayBranch(branch string) string {
	if branch == "" {
		return "(detached HEAD)"
	}
	return branch
}

// CancelRemoveWorktree invalidates the pending confirmation.
func (c *Controller) CancelRemoveWorktree() {
	c.mu.Lock()
	c.pendingWorktreeRemove = nil
	c.mu.Unlock()
}

// ConfirmRemoveWorktree rechecks safety, then uses Git without --force.
func (c *Controller) ConfirmRemoveWorktree(ctx context.Context, confirmation WorktreeRemoveConfirmation) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingWorktreeRemove
	if pending == nil || pending.nonce != confirmation.nonce || pending.Force != confirmation.Force || !sameDirectory(pending.Path, confirmation.Path) {
		c.mu.Unlock()
		return fmt.Errorf("remove worktree: confirmation is no longer pending")
	}
	c.pendingWorktreeRemove = nil
	c.mu.Unlock()

	project := c.Snapshot().Project
	if project.Root == "" {
		return ErrNoProject
	}
	if !project.IsRepository() {
		return ErrNotRepository
	}
	worktrees, err := readWorktrees(ctx, project.RepositoryRoot, c.currentRoot())
	if err != nil {
		return err
	}
	worktree, err := findWorktree(worktrees, pending.Path)
	if err != nil {
		return err
	}
	if pending.Force {
		if err := worktreeForceRemovalError(worktree); err != nil {
			return err
		}
		if !worktree.Dirty {
			return fmt.Errorf("remove worktree: %s no longer has uncommitted changes; review it and request removal without force", worktree.Path)
		}
		head := worktree.Head
		status, err := worktreeStatusFingerprint(ctx, worktree.Path)
		if err != nil {
			return err
		}
		if head != pending.head || status != pending.status {
			return fmt.Errorf("remove worktree: uncommitted changes at %s changed since the force removal request; review them and request force removal again", worktree.Path)
		}
		result, err := runGit(ctx, project.RepositoryRoot, "worktree", "remove", "--force", "--", worktree.Path)
		if err != nil {
			return c.publishGitError("Could not force remove worktree at "+worktree.Path, result, err)
		}
		return nil
	}
	if err := worktreeRemovalError(worktree); err != nil {
		return err
	}
	result, err := runGit(ctx, project.RepositoryRoot, "worktree", "remove", "--", worktree.Path)
	if err != nil {
		return c.publishGitError("Could not remove worktree at "+worktree.Path, result, err)
	}
	return nil
}

func findWorktree(worktrees []Worktree, path string) (*Worktree, error) {
	for i := range worktrees {
		if sameDirectory(worktrees[i].Path, path) {
			return &worktrees[i], nil
		}
	}
	return nil, fmt.Errorf("remove worktree: %s is not a worktree of the current Project", path)
}

func worktreeRemovalError(worktree *Worktree) error {
	return worktreeRemovalEligibilityError(worktree, false)
}

func worktreeForceRemovalError(worktree *Worktree) error {
	return worktreeRemovalEligibilityError(worktree, true)
}

func worktreeRemovalEligibilityError(worktree *Worktree, allowDirty bool) error {
	switch {
	case worktree.Current:
		return fmt.Errorf("remove worktree: %s is the current Project; open another Project to remove it", worktree.Path)
	case worktree.Main:
		return fmt.Errorf("remove worktree: %s is the main worktree", worktree.Path)
	case worktree.Locked:
		if worktree.LockReason != "" {
			return fmt.Errorf("remove worktree: %s is locked: %s", worktree.Path, worktree.LockReason)
		}
		return fmt.Errorf("remove worktree: %s is locked", worktree.Path)
	case worktree.Missing:
		return fmt.Errorf("remove worktree: %s is missing; prune it with Git before removing", worktree.Path)
	case worktree.Prunable:
		if worktree.PruneReason != "" {
			return fmt.Errorf("remove worktree: %s is prunable: %s; prune it with Git first", worktree.Path, worktree.PruneReason)
		}
		return fmt.Errorf("remove worktree: %s is prunable; prune it with Git first", worktree.Path)
	case worktree.StatusError != "":
		return fmt.Errorf("remove worktree: could not inspect %s: %s", worktree.Path, worktree.StatusError)
	case worktree.Dirty && !allowDirty:
		return fmt.Errorf("remove worktree: %s has uncommitted changes; commit or discard them before removing", worktree.Path)
	default:
		return nil
	}
}
