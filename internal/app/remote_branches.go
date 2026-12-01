package app

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// RemoteBranch is a branch known from a remote-tracking ref.
type RemoteBranch struct {
	Remote string
	Name   string
	Ref    string
}

// RemoteBranchDeleteConfirmation describes a cancelable remote ref deletion.
// The remote is contacted only by ConfirmDeleteRemoteBranch.
type RemoteBranchDeleteConfirmation struct {
	Remote string
	Name   string
	Impact string
	nonce  uint64
}

// RequestDeleteRemoteBranch validates an explicit remote branch deletion.
// It never fetches, so it can describe a branch even if its tracking ref is stale.
func (c *Controller) RequestDeleteRemoteBranch(ctx context.Context, remote, branch string) (RemoteBranchDeleteConfirmation, error) {
	remote = strings.TrimSpace(remote)
	branch = strings.TrimSpace(branch)
	if remote == "" {
		return RemoteBranchDeleteConfirmation{}, fmt.Errorf("delete remote branch: remote is required")
	}
	if branch == "" {
		return RemoteBranchDeleteConfirmation{}, fmt.Errorf("delete remote branch: branch name is required")
	}
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if root == "" {
		return RemoteBranchDeleteConfirmation{}, fmt.Errorf("delete remote branch: no Project is open")
	}
	remotes, err := readRemotes(ctx, root)
	if err != nil {
		return RemoteBranchDeleteConfirmation{}, err
	}
	exists := false
	for _, candidate := range remotes {
		if candidate.Name == remote {
			exists = true
			break
		}
	}
	if !exists {
		return RemoteBranchDeleteConfirmation{}, fmt.Errorf("delete remote branch: remote %s does not exist", remote)
	}
	result, err := runGit(ctx, root, "check-ref-format", "refs/heads/"+branch)
	if err != nil {
		return RemoteBranchDeleteConfirmation{}, fmt.Errorf("delete remote branch: invalid branch name %q: %s", branch, strings.TrimSpace(result.stderr))
	}
	impact := fmt.Sprintf("Delete remote branch %s/%s from remote %s. This removes the remote ref for collaborators and may make commits reachable only from local branches. Local branches and commits are kept. Cancel is the safe default.", remote, branch, remote)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.remoteBranchDeleteNonce++
	confirmation := RemoteBranchDeleteConfirmation{
		Remote: remote,
		Name:   branch,
		Impact: impact,
		nonce:  c.remoteBranchDeleteNonce,
	}
	c.pendingRemoteBranchDelete = &confirmation
	return confirmation, nil
}

// CancelDeleteRemoteBranch invalidates the pending confirmation without network access.
func (c *Controller) CancelDeleteRemoteBranch() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pendingRemoteBranchDelete = nil
}

// ConfirmDeleteRemoteBranch deletes exactly the requested remote ref.
// Local branches and commits are never removed.
func (c *Controller) ConfirmDeleteRemoteBranch(ctx context.Context, confirmation RemoteBranchDeleteConfirmation) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingRemoteBranchDelete
	if pending == nil || pending.nonce != confirmation.nonce ||
		pending.Remote != confirmation.Remote || pending.Name != confirmation.Name {
		c.mu.Unlock()
		return fmt.Errorf("delete remote branch: confirmation is no longer pending")
	}
	c.pendingRemoteBranchDelete = nil
	root := c.state.Project.Root
	c.mu.Unlock()
	operationCtx, finish := c.beginRemoteOperation(ctx, RemoteOperation{
		Kind:     "delete-remote-branch",
		Remote:   pending.Remote,
		Branch:   pending.Name,
		Running:  true,
		Progress: "Deleting " + pending.Remote + "/" + pending.Name + "…",
	})
	result, err := c.runRemoteGit(operationCtx, root, "push", "--delete", "--progress", "--", pending.Remote, "refs/heads/"+pending.Name)
	canceled := operationCtx.Err()
	finish()
	if err != nil {
		if canceled != nil {
			return c.publishRemoteCancellation("Delete remote branch canceled", result, err, canceled)
		}
		return c.publishGitError("Could not delete remote branch "+pending.Remote+"/"+pending.Name, result, err)
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return err
	}
	if err := c.refreshRemoteBranches(ctx, root); err != nil {
		return err
	}
	c.publishRemoteSuccess("Deleted remote branch "+pending.Remote+"/"+pending.Name, result)
	return nil
}

// readRemoteBranches lists non-symbolic remote-tracking refs. Remote names may
// contain slashes, so matching uses the longest configured remote name first.
func readRemoteBranches(ctx context.Context, root string) ([]RemoteBranch, error) {
	result, err := runGit(ctx, root, "for-each-ref", "--format=%(refname)%00%(symref)", "refs/remotes")
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	remoteResult, err := runGit(ctx, root, "remote")
	if err != nil {
		return nil, gitCommandError(remoteResult, err)
	}
	remotes := make([]string, 0)
	for _, line := range strings.Split(strings.TrimSpace(remoteResult.stdout), "\n") {
		if name := strings.TrimSpace(line); name != "" {
			remotes = append(remotes, name)
		}
	}
	sort.Slice(remotes, func(i, j int) bool { return len(remotes[i]) > len(remotes[j]) })
	branches := make([]RemoteBranch, 0)
	for _, line := range strings.Split(strings.TrimSpace(result.stdout), "\n") {
		if line == "" {
			continue
		}
		fields := strings.SplitN(line, "\x00", 2)
		if len(fields) != 2 || fields[1] != "" {
			continue
		}
		ref := fields[0]
		for _, remote := range remotes {
			prefix := "refs/remotes/" + remote + "/"
			if strings.HasPrefix(ref, prefix) {
				name := strings.TrimPrefix(ref, prefix)
				if name != "" && name != "HEAD" {
					branches = append(branches, RemoteBranch{Remote: remote, Name: name, Ref: ref})
				}
				break
			}
		}
	}
	sort.Slice(branches, func(i, j int) bool {
		if branches[i].Remote != branches[j].Remote {
			return branches[i].Remote < branches[j].Remote
		}
		return branches[i].Name < branches[j].Name
	})
	return branches, nil
}

func (c *Controller) refreshRemoteBranches(ctx context.Context, root string) error {
	branches, err := readRemoteBranches(ctx, root)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Project.Root != root {
		return fmt.Errorf("refresh remote branches: Project changed")
	}
	c.state.RemoteBranches = branches
	c.signalLocked()
	return nil
}
