package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// RemoteOperation describes the single explicitly requested remote command.
type RemoteOperation struct {
	Kind     string
	Remote   string
	Branch   string
	Running  bool
	Progress string
}

// Fetch explicitly updates remote-tracking refs without changing the worktree.
func (c *Controller) Fetch(ctx context.Context, remote string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	operationCtx, finish := c.beginRemoteOperation(ctx, RemoteOperation{Kind: "fetch", Remote: remote, Running: true, Progress: "Fetching " + remote + "…"})
	result, err := c.runRemoteGit(operationCtx, root, "fetch", "--progress", "--", remote)
	canceled := operationCtx.Err()
	finish()
	if err != nil {
		if canceled != nil {
			return c.publishRemoteCancellation("Fetch canceled", result, err, canceled)
		}
		return c.publishGitError("Could not fetch "+remote, result, err)
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return err
	}
	if err := c.refreshRemotes(ctx, root); err != nil {
		return err
	}
	c.publishRemoteSuccess("Fetched "+remote, result)
	return nil
}

// Pull explicitly fetches and integrates the configured upstream.
func (c *Controller) Pull(ctx context.Context) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	return c.pullLocked(ctx)
}

func (c *Controller) pullLocked(ctx context.Context) error {
	c.mu.RLock()
	root := c.state.Project.Root
	canonicalRoot := c.resolvedRoot
	c.mu.RUnlock()
	branches, current, err := readBranches(ctx, root)
	upstream := current
	for _, branch := range branches {
		if branch.Name == current {
			upstream = branch.Upstream
		}
	}
	if err != nil {
		return err
	}
	c.mu.RLock()
	unsaved := c.unsavedPathsLocked()
	c.mu.RUnlock()
	if len(unsaved) > 0 {
		return fmt.Errorf("pull: save or discard unsaved changes before pulling: %s", strings.Join(unsaved, ", "))
	}
	operationCtx, finish := c.beginRemoteOperation(ctx, RemoteOperation{Kind: "pull", Remote: upstream, Branch: current, Running: true, Progress: "Pulling " + upstream + "…"})
	result, err := c.runRemoteGit(operationCtx, root, "pull", "--progress", "--no-edit", "--no-rebase", "--")
	canceled := operationCtx.Err()
	finish()
	if err != nil {
		_ = c.reloadDocumentsAfterBranchSwitch(root, canonicalRoot)
		_ = c.refreshBranches(context.Background(), root)
		_ = c.refreshRemotes(context.Background(), root)
		_ = c.refreshSourceControlNow(context.Background(), nil)
		if canceled != nil {
			return c.publishRemoteCancellation("Pull canceled", result, err, canceled)
		}
		return c.publishGitError("Could not pull "+upstream, result, err)
	}
	if err := c.reloadDocumentsAfterBranchSwitch(root, canonicalRoot); err != nil {
		return err
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return err
	}
	if err := c.refreshRemotes(ctx, root); err != nil {
		return err
	}
	if err := c.refreshSourceControlNow(ctx, nil); err != nil {
		return err
	}
	if upstream == "" {
		upstream = current
	}
	c.publishRemoteSuccess("Pulled "+upstream, result)
	return nil
}

// ErrUpstreamNotConfigured identifies pushes that need an explicit publish destination.
var ErrUpstreamNotConfigured = errors.New("upstream not configured")

// PushOptions selects an explicit destination or the branch's configured upstream.
type PushOptions struct {
	Remote         string
	Branch         string
	SetUpstream    bool
	ForceWithLease bool
	FollowTags     bool
}

// Sync explicitly pulls and then pushes the configured upstream.
func (c *Controller) Sync(ctx context.Context) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	if err := c.pullLocked(ctx); err != nil {
		return err
	}
	result, err := c.pushLocked(ctx, PushOptions{})
	if err != nil {
		return err
	}
	c.mu.RLock()
	root := c.state.Project.Root
	current := c.state.CurrentBranch
	c.mu.RUnlock()
	branches, _, branchErr := readBranches(ctx, root)
	if branchErr != nil {
		return branchErr
	}
	upstream := current
	for _, branch := range branches {
		if branch.Name == current && branch.Upstream != "" {
			upstream = branch.Upstream
		}
	}
	c.publishRemoteSuccess("Synced "+upstream, result)
	return nil
}

// Push explicitly publishes commits, using --force-with-lease only when requested.
func (c *Controller) Push(ctx context.Context, options PushOptions) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	_, err := c.pushLocked(ctx, options)
	return err
}

func (c *Controller) pushLocked(ctx context.Context, options PushOptions) (gitResult, error) {
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	branches, current, err := readBranches(ctx, root)
	if err != nil {
		return gitResult{}, err
	}
	remote, branch := options.Remote, options.Branch
	upstreamConfigured := false
	if remote == "" {
		for _, candidate := range branches {
			if candidate.Name == current {
				remote = candidate.UpstreamRemote
				if remote == "" {
					remote, _, _ = strings.Cut(candidate.Upstream, "/")
				}
				upstreamConfigured = candidate.Upstream != ""
			}
		}
	}
	if options.Remote == "" && options.Branch == "" && !upstreamConfigured {
		remotes, remoteErr := readRemotes(ctx, root)
		if remoteErr != nil {
			return gitResult{}, remoteErr
		}
		names := make([]string, 0, len(remotes))
		for _, candidate := range remotes {
			names = append(names, candidate.Name)
		}
		available := "add a remote first"
		if len(names) > 0 {
			available = "available remotes: " + strings.Join(names, ", ")
		}
		err := fmt.Errorf("%w: branch %s has no upstream; choose a remote and branch (%s), then set the upstream to publish it", ErrUpstreamNotConfigured, current, available)
		c.mu.Lock()
		c.state.Notification = &Notification{Summary: "Push needs an upstream", Detail: err.Error()}
		c.signalLocked()
		c.mu.Unlock()
		return gitResult{}, err
	}
	if branch == "" {
		branch = current
	}
	operationCtx, finish := c.beginRemoteOperation(ctx, RemoteOperation{Kind: "push", Remote: remote, Branch: branch, Running: true, Progress: "Pushing " + branch + "…"})
	args := []string{"push", "--progress"}
	if options.ForceWithLease {
		args = append(args, "--force-with-lease")
	}
	if options.SetUpstream {
		args = append(args, "--set-upstream")
	}
	if options.FollowTags {
		args = append(args, "--follow-tags")
	}
	args = append(args, "--")
	if options.Remote != "" {
		args = append(args, options.Remote)
	}
	if options.Branch != "" {
		args = append(args, options.Branch)
	}
	result, err := c.runRemoteGit(operationCtx, root, args...)
	canceled := operationCtx.Err()
	finish()
	if err != nil {
		if canceled != nil {
			return result, c.publishRemoteCancellation("Push canceled", result, err, canceled)
		}
		return result, c.publishGitError("Could not push "+branch, result, err)
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return result, err
	}
	summary := "Pushed " + branch
	if remote != "" {
		summary += " to " + remote
	}
	c.publishRemoteSuccess(summary, result)
	return result, nil
}

type remoteStream struct {
	buffer   *bytes.Buffer
	onOutput func(string)
}

func (writer remoteStream) Write(data []byte) (int, error) {
	n, err := writer.buffer.Write(data)
	writer.onOutput(string(data))
	return n, err
}

func (c *Controller) runRemoteGit(ctx context.Context, root string, args ...string) (gitResult, error) {
	allArgs := append([]string{"--no-optional-locks"}, args...)
	cmd := exec.CommandContext(ctx, "git", allArgs...)
	prepareRemoteProcess(cmd)
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = remoteStream{buffer: &stdout, onOutput: c.updateRemoteProgress}
	cmd.Stderr = remoteStream{buffer: &stderr, onOutput: c.updateRemoteProgress}
	err := cmd.Run()
	result := gitResult{command: "git " + strings.Join(allArgs, " "), stdout: stdout.String(), stderr: stderr.String()}
	if err == nil {
		return result, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		result.exitCode = exit.ExitCode()
	}
	return result, err
}

func (c *Controller) updateRemoteProgress(output string) {
	parts := strings.FieldsFunc(output, func(r rune) bool { return r == '\r' || r == '\n' })
	if len(parts) == 0 {
		return
	}
	progress := strings.TrimSpace(parts[len(parts)-1])
	if progress == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.RemoteOperation == nil || !c.state.RemoteOperation.Running {
		return
	}
	c.state.RemoteOperation.Progress = progress
	c.signalLocked()
}

func (c *Controller) beginRemoteOperation(ctx context.Context, operation RemoteOperation) (context.Context, func()) {
	operationCtx, cancel := context.WithCancel(ctx)
	stopControllerCancellation := context.AfterFunc(c.ctx, cancel)
	c.mu.Lock()
	c.remoteCancel = cancel
	c.state.RemoteOperation = &operation
	c.signalLocked()
	c.mu.Unlock()
	return operationCtx, func() {
		stopControllerCancellation()
		cancel()
		c.mu.Lock()
		c.remoteCancel = nil
		c.state.RemoteOperation = nil
		c.signalLocked()
		c.mu.Unlock()
	}
}

// CancelRemoteOperation requests cancellation of the active explicit command.
func (c *Controller) CancelRemoteOperation() {
	c.mu.RLock()
	cancel := c.remoteCancel
	c.mu.RUnlock()
	if cancel != nil {
		cancel()
	}
}

func (c *Controller) publishRemoteCancellation(summary string, result gitResult, commandErr, canceled error) error {
	diagnostic := gitCommandError(result, commandErr)
	c.mu.Lock()
	c.state.Notification = &Notification{Summary: summary, Detail: diagnostic.Error() + "\n" + canceled.Error()}
	c.signalLocked()
	c.mu.Unlock()
	return fmt.Errorf("%s: %w\n%s", summary, canceled, diagnostic)
}
