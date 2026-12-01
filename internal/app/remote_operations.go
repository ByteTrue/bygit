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
	return c.fetch(ctx, remote, false)
}

// FetchPrune fetches one remote and deletes remote-tracking refs that no longer exist there.
func (c *Controller) FetchPrune(ctx context.Context, remote string) error {
	return c.fetch(ctx, remote, true)
}

// FetchAll explicitly fetches every configured remote and diagnoses each failure.
func (c *Controller) FetchAll(ctx context.Context) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	remotes, err := readRemotes(ctx, root)
	if err != nil {
		return err
	}
	if len(remotes) == 0 {
		message := c.text(KeyNoRemotesConfigured)
		c.mu.Lock()
		c.state.Notification = &Notification{Summary: c.textLocked(KeyCouldNotFetchAllRemotes), Detail: message}
		c.signalLocked()
		c.mu.Unlock()
		return fmt.Errorf("fetch all: %s", message)
	}
	operationCtx, finish := c.beginRemoteOperation(ctx, RemoteOperation{Kind: "fetch-all", Remote: "all", Running: true, Progress: c.text(KeyFetchingAllRemotes)})
	results := make([]gitResult, 0, len(remotes))
	failures := make([]string, 0)
	for _, remote := range remotes {
		if operationCtx.Err() != nil {
			break
		}
		c.setRemoteProgress(c.text(KeyFetchingRemote, remote.Name))
		result, fetchErr := c.runRemoteGit(operationCtx, root, "fetch", "--progress", "--", remote.Name)
		results = append(results, result)
		if fetchErr != nil {
			failures = append(failures, remote.Name+": "+gitCommandError(result, fetchErr).Error())
		}
	}
	canceled := operationCtx.Err()
	finish()
	result := combineRemoteResults(results)
	if canceled != nil {
		_ = c.refreshBranches(context.Background(), root)
		_ = c.refreshRemotes(context.Background(), root)
		return c.publishRemoteCancellation(KeyFetchAllCanceled, result, canceled, canceled)
	}
	if len(failures) > 0 {
		_ = c.refreshBranches(context.Background(), root)
		_ = c.refreshRemotes(context.Background(), root)
		return c.publishRemoteFailures(KeyCouldNotFetchAllRemotes, failures)
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return err
	}
	if err := c.refreshRemotes(ctx, root); err != nil {
		return err
	}
	c.publishRemoteSuccess(KeyFetchedAllRemotes, result)
	return nil
}

func (c *Controller) fetch(ctx context.Context, remote string, prune bool) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	operation := RemoteOperation{Kind: "fetch", Remote: remote, Running: true, Progress: c.text(KeyFetchingRemote, remote)}
	summary := KeyFetchedRemote
	args := []string{"fetch", "--progress"}
	if prune {
		operation.Progress = c.text(KeyPruningRemote, remote)
		summary = KeyPrunedRemote
		args = append(args, "--prune")
	}
	args = append(args, "--", remote)
	operationCtx, finish := c.beginRemoteOperation(ctx, operation)
	result, err := c.runRemoteGit(operationCtx, root, args...)
	canceled := operationCtx.Err()
	finish()
	if err != nil {
		if canceled != nil {
			return c.publishRemoteCancellation(KeyFetchCanceled, result, err, canceled)
		}
		return c.publishGitError(KeyCouldNotFetchRemote, result, err, remote)
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return err
	}
	if err := c.refreshRemotes(ctx, root); err != nil {
		return err
	}
	c.publishRemoteSuccess(summary, result, remote)
	return nil
}

// publishRemoteFailures keeps each remote's failure attributed in the notification and returned error.
func (c *Controller) publishRemoteFailures(key MessageKey, failures []string, args ...any) error {
	detail := redactCredentialText(strings.Join(failures, "\n"))
	c.mu.Lock()
	summary := c.textLocked(key, args...)
	c.publishNotificationLocked(&Notification{Summary: summary, Detail: detail}, notificationOperation)
	c.mu.Unlock()
	c.signal()
	return fmt.Errorf("%s: %s", summary, detail)
}

func combineRemoteResults(results []gitResult) gitResult {
	var combined gitResult
	for index, result := range results {
		if index > 0 {
			combined.command += "; "
		}
		combined.command += result.command
		combined.stdout += result.stdout
		combined.stderr += result.stderr
		if result.exitCode != 0 {
			combined.exitCode = result.exitCode
		}
	}
	return combined
}

// Pull explicitly fetches and merges the configured upstream.
func (c *Controller) Pull(ctx context.Context) error {
	return c.pull(ctx, false)
}

// PullRebase fetches and replays local commits on top of the configured upstream.
func (c *Controller) PullRebase(ctx context.Context) error {
	return c.pull(ctx, true)
}

func (c *Controller) pull(ctx context.Context, rebase bool) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	return c.pullLocked(ctx, rebase)
}

func (c *Controller) pullLocked(ctx context.Context, rebase bool) error {
	c.mu.RLock()
	root := c.state.Project.Root
	canonicalRoot := c.resolvedRoot
	c.mu.RUnlock()
	branches, current, err := readBranches(ctx, root)
	if err != nil {
		return err
	}
	upstream := current
	for _, branch := range branches {
		if branch.Name == current {
			upstream = branch.Upstream
		}
	}
	c.mu.RLock()
	unsaved := c.unsavedPathsLocked()
	c.mu.RUnlock()
	if len(unsaved) > 0 {
		return fmt.Errorf("pull: save or discard unsaved changes before pulling: %s", strings.Join(unsaved, ", "))
	}
	operationCtx, finish := c.beginRemoteOperation(ctx, RemoteOperation{Kind: "pull", Remote: upstream, Branch: current, Running: true, Progress: c.text(KeyPullingUpstream, upstream)})
	args := []string{"pull", "--progress", "--no-edit"}
	if rebase {
		args = append(args, "--rebase")
	} else {
		args = append(args, "--no-rebase")
	}
	args = append(args, "--")
	result, err := c.runRemoteGit(operationCtx, root, args...)
	canceled := operationCtx.Err()
	finish()
	if err != nil {
		_ = c.reloadDocumentsAfterBranchSwitch(root, canonicalRoot)
		_ = c.refreshBranches(context.Background(), root)
		_ = c.refreshRemotes(context.Background(), root)
		_ = c.refreshSourceControlNow(context.Background(), nil)
		if canceled != nil {
			return c.publishRemoteCancellation(KeyPullCanceled, result, err, canceled)
		}
		return c.publishGitError(KeyCouldNotPullUpstream, result, err, upstream)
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
	summary := KeyPulledUpstream
	if rebase {
		summary = KeyRebasedUpstream
	}
	c.publishRemoteSuccess(summary, result, upstream)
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
	force          bool
}

// Sync explicitly pulls with a merge and then pushes the configured upstream.
func (c *Controller) Sync(ctx context.Context) error {
	return c.sync(ctx, false)
}

// SyncRebase explicitly pulls with rebase and then pushes the configured upstream.
func (c *Controller) SyncRebase(ctx context.Context) error {
	return c.sync(ctx, true)
}

func (c *Controller) sync(ctx context.Context, rebase bool) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	if err := c.pullLocked(ctx, rebase); err != nil {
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
	c.publishRemoteSuccess(KeySyncedUpstream, result, upstream)
	return nil
}

// Push explicitly publishes commits, using --force-with-lease only when requested.
// Plain --force is never reachable here; it requires the single-use force push confirmation.
func (c *Controller) Push(ctx context.Context, options PushOptions) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	_, err := c.pushLocked(ctx, options)
	return err
}

func resolvePushDestination(branches []Branch, current, remote, branch string) (string, string, bool) {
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
	return remote, branch, upstreamConfigured
}

func (c *Controller) pushNeedsUpstream(ctx context.Context, root, current string) error {
	remotes, remoteErr := readRemotes(ctx, root)
	if remoteErr != nil {
		return remoteErr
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
	c.state.Notification = &Notification{Summary: c.textLocked(KeyPushNeedsUpstream), Detail: err.Error()}
	c.signalLocked()
	c.mu.Unlock()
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
	remote, branch, upstreamConfigured := resolvePushDestination(branches, current, options.Remote, options.Branch)
	if options.Remote == "" && options.Branch == "" && !upstreamConfigured {
		return gitResult{}, c.pushNeedsUpstream(ctx, root, current)
	}
	if branch == "" {
		branch = current
	}
	operationCtx, finish := c.beginRemoteOperation(ctx, RemoteOperation{Kind: "push", Remote: remote, Branch: branch, Running: true, Progress: c.text(KeyPushingBranch, branch)})
	args := []string{"push", "--progress"}
	if options.ForceWithLease {
		args = append(args, "--force-with-lease")
	}
	if options.force {
		args = append(args, "--force")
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
			return result, c.publishRemoteCancellation(KeyPushCanceled, result, err, canceled)
		}
		return result, c.publishGitError(KeyCouldNotPushBranch, result, err, branch)
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return result, err
	}
	summary := KeyPushedBranch
	if options.force {
		summary = KeyForcePushedBranch
	}
	if remote != "" {
		if options.force {
			summary = KeyForcePushedTo
		} else {
			summary = KeyPushedTo
		}
		c.publishRemoteSuccess(summary, result, branch, remote)
	} else {
		c.publishRemoteSuccess(summary, result, branch)
	}
	return result, nil
}

// ForcePushConfirmation is the single-use approval required for plain --force.
type ForcePushConfirmation struct {
	Remote          string
	Branch          string
	Impact          string
	nonce           uint64
	root            string
	requestedRemote string
	requestedBranch string
}

// RequestForcePush describes the history overwrite without changing any ref.
func (c *Controller) RequestForcePush(ctx context.Context, remote, branch string) (ForcePushConfirmation, error) {
	remote = strings.TrimSpace(remote)
	branch = strings.TrimSpace(branch)
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if root == "" {
		return ForcePushConfirmation{}, ErrNoProject
	}
	branches, current, err := readBranches(ctx, root)
	if err != nil {
		return ForcePushConfirmation{}, err
	}
	resolvedRemote, resolvedBranch, upstreamConfigured := resolvePushDestination(branches, current, remote, branch)
	if remote == "" && branch == "" && !upstreamConfigured {
		return ForcePushConfirmation{}, c.pushNeedsUpstream(ctx, root, current)
	}
	if resolvedBranch == "" {
		resolvedBranch = current
	}
	destination := resolvedRemote
	if destination == "" {
		destination = "the configured upstream"
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Project.Root != root {
		return ForcePushConfirmation{}, fmt.Errorf("force push: project changed while preparing confirmation")
	}
	c.forcePushNonce++
	confirmation := ForcePushConfirmation{
		Remote:          resolvedRemote,
		Branch:          resolvedBranch,
		Impact:          c.text(KeyForcePushImpact, resolvedBranch, destination, destination),
		nonce:           c.forcePushNonce,
		root:            root,
		requestedRemote: remote,
		requestedBranch: branch,
	}
	c.pendingForcePush = &confirmation
	return confirmation, nil
}

// CancelForcePush invalidates the pending approval without changing any ref.
func (c *Controller) CancelForcePush() {
	c.mu.Lock()
	c.pendingForcePush = nil
	c.mu.Unlock()
}

// ConfirmForcePush performs only the most recently requested, still-pending force push.
func (c *Controller) ConfirmForcePush(ctx context.Context, confirmation ForcePushConfirmation) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingForcePush
	if pending == nil || pending.nonce != confirmation.nonce || pending.Remote != confirmation.Remote || pending.Branch != confirmation.Branch || pending.root != confirmation.root || c.state.Project.Root != confirmation.root {
		c.mu.Unlock()
		return fmt.Errorf("force push: confirmation is no longer pending")
	}
	c.pendingForcePush = nil
	requestedRemote, requestedBranch, root := pending.requestedRemote, pending.requestedBranch, pending.root
	c.mu.Unlock()
	branches, current, err := readBranches(ctx, root)
	if err != nil {
		return err
	}
	remote, branch, upstreamConfigured := resolvePushDestination(branches, current, requestedRemote, requestedBranch)
	if requestedRemote == "" && requestedBranch == "" && !upstreamConfigured {
		return c.pushNeedsUpstream(ctx, root, current)
	}
	if branch == "" {
		branch = current
	}
	if remote != confirmation.Remote || branch != confirmation.Branch {
		return fmt.Errorf("force push: branch or upstream changed since confirmation; request force push again")
	}
	_, err = c.pushLocked(ctx, PushOptions{Remote: requestedRemote, Branch: requestedBranch, force: true})
	return err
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
	c.setRemoteProgress(strings.TrimSpace(parts[len(parts)-1]))
}

func (c *Controller) setRemoteProgress(progress string) {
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

func (c *Controller) publishRemoteCancellation(key MessageKey, result gitResult, commandErr, canceled error, args ...any) error {
	diagnostic := gitCommandError(result, commandErr)
	c.mu.Lock()
	summary := c.textLocked(key, args...)
	c.state.Notification = &Notification{Summary: summary, Detail: diagnostic.Error() + "\n" + canceled.Error()}
	c.signalLocked()
	c.mu.Unlock()
	return fmt.Errorf("%s: %w\n%s", summary, canceled, diagnostic)
}
