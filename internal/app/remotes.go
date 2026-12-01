package app

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// Remote describes a named Git synchronization target.
type Remote struct {
	Name    string
	URL     string
	PushURL string
}

// RemoteChangeKind identifies a dangerous remote configuration edit.
type RemoteChangeKind string

const (
	RemoteChangeSetURL RemoteChangeKind = "set-url"
	RemoteChangeRename RemoteChangeKind = "rename"
	RemoteChangeRemove RemoteChangeKind = "remove"
)

// RemoteChange is a cancelable confirmation for a dangerous remote edit.
type RemoteChange struct {
	Kind    RemoteChangeKind
	Name    string
	NewName string
	URL     string
	Impact  string
	nonce   uint64
}

// AddRemote adds a named target through system Git and refreshes Source Control.
func (c *Controller) AddRemote(ctx context.Context, name, remoteURL string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if err := validateRemoteName(ctx, root, name); err != nil {
		return c.publishRemoteInputError("Could not add remote "+remoteLabel(name), err)
	}
	if err := validateRemoteURL(remoteURL); err != nil {
		return c.publishRemoteInputError("Could not add remote "+name, err)
	}
	result, err := runGit(ctx, root, "remote", "add", "--", name, remoteURL)
	result = redactRemoteResult(result, remoteURL)
	if err != nil {
		return c.publishGitError("Could not add remote "+name, result, err)
	}
	if err := c.refreshRemotes(ctx, root); err != nil {
		return err
	}
	c.publishRemoteSuccess("Remote "+name+" added", result)
	return nil
}

// RequestRemoteChange describes the edit and impact without changing Git config.
func (c *Controller) RequestRemoteChange(ctx context.Context, kind RemoteChangeKind, name, newName, remoteURL string) (RemoteChange, error) {
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if root == "" {
		return RemoteChange{}, fmt.Errorf("remote change: no Project is open")
	}
	if err := validateRemoteName(ctx, root, name); err != nil {
		return RemoteChange{}, err
	}
	var impact string
	switch kind {
	case RemoteChangeSetURL:
		if err := validateRemoteURL(remoteURL); err != nil {
			return RemoteChange{}, err
		}
		impact = fmt.Sprintf("Change remote %s URL to %s? Future fetch, pull and push commands use the new URL.", name, redactRemoteURL(remoteURL))
	case RemoteChangeRename:
		if err := validateRemoteName(ctx, root, newName); err != nil {
			return RemoteChange{}, err
		}
		if newName == name {
			return RemoteChange{}, fmt.Errorf("remote rename: new name must differ from %s", name)
		}
		impact = fmt.Sprintf("Rename remote %s to %s? Git updates remote-tracking refs and branch upstream configuration; nothing is pushed.", name, newName)
	case RemoteChangeRemove:
		impact = fmt.Sprintf("Remove remote %s? Git deletes its remote-tracking refs and removes branch upstream configuration that points to it. Local branches and commits are kept.", name)
	default:
		return RemoteChange{}, fmt.Errorf("remote change: unknown kind %q", kind)
	}
	remotes, err := readRemotes(ctx, root)
	if err != nil {
		return RemoteChange{}, err
	}
	exists := false
	for _, remote := range remotes {
		if remote.Name == name {
			exists = true
		}
		if kind == RemoteChangeRename && remote.Name == newName {
			return RemoteChange{}, fmt.Errorf("remote rename: remote %s already exists", newName)
		}
	}
	if !exists {
		return RemoteChange{}, fmt.Errorf("remote %s does not exist", name)
	}
	c.mu.Lock()
	c.remoteChangeNonce++
	change := RemoteChange{
		Kind: kind, Name: name, NewName: newName, URL: remoteURL, Impact: impact,
		nonce: c.remoteChangeNonce,
	}
	c.pendingRemoteChange = &change
	c.mu.Unlock()
	return change, nil
}

// CancelRemoteChange invalidates the pending confirmation.
func (c *Controller) CancelRemoteChange() {
	c.mu.Lock()
	c.pendingRemoteChange = nil
	c.mu.Unlock()
}

// ConfirmRemoteChange applies exactly the configuration edit that was requested.
func (c *Controller) ConfirmRemoteChange(ctx context.Context, change RemoteChange) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingRemoteChange
	if pending == nil || pending.nonce != change.nonce || pending.Kind != change.Kind ||
		pending.Name != change.Name || pending.NewName != change.NewName || pending.URL != change.URL {
		c.mu.Unlock()
		return fmt.Errorf("remote change: confirmation is no longer pending")
	}
	c.pendingRemoteChange = nil
	root := c.state.Project.Root
	c.mu.Unlock()
	switch change.Kind {
	case RemoteChangeSetURL:
		return c.setRemoteURLLocked(ctx, root, change.Name, change.URL)
	case RemoteChangeRename:
		return c.renameRemoteLocked(ctx, root, change.Name, change.NewName)
	case RemoteChangeRemove:
		return c.removeRemoteLocked(ctx, root, change.Name)
	default:
		return fmt.Errorf("remote change: unknown kind %q", change.Kind)
	}
}

func (c *Controller) removeRemoteLocked(ctx context.Context, root, name string) error {
	result, err := runGit(ctx, root, "remote", "remove", "--", name)
	if err != nil {
		return c.publishGitError("Could not remove remote "+name, result, err)
	}
	if err := c.refreshRemotes(ctx, root); err != nil {
		return err
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return err
	}
	c.publishRemoteSuccess("Remote "+name+" removed", result)
	return nil
}

func (c *Controller) setRemoteURLLocked(ctx context.Context, root, name, remoteURL string) error {
	result, err := runGit(ctx, root, "remote", "set-url", "--", name, remoteURL)
	result = redactRemoteResult(result, remoteURL)
	if err != nil {
		return c.publishGitError("Could not update remote "+name, result, err)
	}
	if err := c.refreshRemotes(ctx, root); err != nil {
		return err
	}
	c.publishRemoteSuccess("Remote "+name+" URL updated", result)
	return nil
}

func (c *Controller) renameRemoteLocked(ctx context.Context, root, oldName, newName string) error {
	result, err := runGit(ctx, root, "remote", "rename", "--", oldName, newName)
	if err != nil {
		return c.publishGitError("Could not rename remote "+oldName, result, err)
	}
	if err := c.refreshRemotes(ctx, root); err != nil {
		return err
	}
	if err := c.refreshBranches(ctx, root); err != nil {
		return err
	}
	c.publishRemoteSuccess("Remote "+oldName+" renamed to "+newName, result)
	return nil
}

func (c *Controller) refreshRemotes(ctx context.Context, root string) error {
	remotes, err := readRemotes(ctx, root)
	if err != nil {
		return err
	}
	remoteBranches, err := readRemoteBranches(ctx, root)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Project.Root != root {
		return fmt.Errorf("refresh remotes: Project changed")
	}
	c.state.Remotes = remotes
	c.state.RemoteBranches = remoteBranches
	c.signalLocked()
	return nil
}

func readRemotes(ctx context.Context, root string) ([]Remote, error) {
	result, err := runGit(ctx, root, "remote", "-v")
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	byName := make(map[string]*Remote)
	for _, line := range strings.Split(strings.TrimSpace(result.stdout), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 3 {
			return nil, fmt.Errorf("parse Git remotes: malformed record %q", line)
		}
		remote := byName[fields[0]]
		if remote == nil {
			remote = &Remote{Name: fields[0]}
			byName[fields[0]] = remote
		}
		switch fields[2] {
		case "(fetch)":
			remote.URL = redactRemoteURL(fields[1])
		case "(push)":
			remote.PushURL = redactRemoteURL(fields[1])
		default:
			return nil, fmt.Errorf("parse Git remotes: unknown direction %q", fields[2])
		}
	}
	remotes := make([]Remote, 0, len(byName))
	for _, remote := range byName {
		remotes = append(remotes, *remote)
	}
	sort.Slice(remotes, func(i, j int) bool { return remotes[i].Name < remotes[j].Name })
	return remotes, nil
}

func (c *Controller) publishRemoteSuccess(summary string, result gitResult) {
	c.mu.Lock()
	c.state.Notification = &Notification{
		Summary: summary,
		Detail:  redactCredentialText(strings.TrimSpace(result.command + "\n" + result.stdout + result.stderr)),
		Success: true,
	}
	c.signalLocked()
	c.mu.Unlock()
}

func (c *Controller) publishRemoteInputError(summary string, err error) error {
	c.mu.Lock()
	c.state.Notification = &Notification{Summary: summary, Detail: err.Error()}
	c.signalLocked()
	c.mu.Unlock()
	return err
}

func validateRemoteName(ctx context.Context, root, name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("remote name is required")
	}
	if name != strings.TrimSpace(name) {
		return fmt.Errorf("remote name %q must not contain leading or trailing whitespace", name)
	}
	if strings.HasPrefix(name, "-") {
		return fmt.Errorf("remote name %q must not start with '-'", name)
	}
	result, err := runGit(ctx, root, "check-ref-format", "refs/heads/"+name)
	if err != nil {
		detail := strings.TrimSpace(result.stderr)
		if detail == "" {
			detail = "Git remote names must be valid ref names without spaces, '..', '~', '^', ':', '?', '*', '[' or control characters"
		}
		return fmt.Errorf("remote name %q is not valid: %s", name, detail)
	}
	return nil
}

func validateRemoteURL(raw string) error {
	display := redactCredentialText(raw)
	if strings.TrimSpace(raw) == "" {
		return fmt.Errorf("remote URL is required")
	}
	if raw != strings.TrimSpace(raw) {
		return fmt.Errorf("remote URL %q must not contain leading or trailing whitespace", display)
	}
	if strings.ContainsAny(raw, " \t\r\n") {
		return fmt.Errorf("remote URL %q must not contain whitespace", display)
	}
	if strings.HasPrefix(raw, "-") {
		return fmt.Errorf("remote URL %q must not start with '-'", display)
	}
	if strings.Contains(raw, "://") {
		parsed, err := url.Parse(raw)
		if err != nil {
			return fmt.Errorf("remote URL %q is not valid: %v", display, err)
		}
		if parsed.Scheme == "" {
			return fmt.Errorf("remote URL %q is not valid: scheme is required", display)
		}
		switch parsed.Scheme {
		case "http", "https", "ssh", "git":
			if parsed.Host == "" {
				return fmt.Errorf("remote URL %q is not valid: host is required", display)
			}
		}
	}
	return nil
}

func remoteLabel(name string) string {
	if strings.TrimSpace(name) == "" {
		return "remote"
	}
	return name
}

func redactRemoteURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.User == nil {
		return raw
	}
	parsed.User = url.User("redacted")
	return parsed.String()
}

func redactRemoteResult(result gitResult, rawURLs ...string) gitResult {
	for _, raw := range rawURLs {
		redacted := redactRemoteURL(raw)
		result.command = strings.ReplaceAll(result.command, raw, redacted)
		result.stdout = strings.ReplaceAll(result.stdout, raw, redacted)
		result.stderr = strings.ReplaceAll(result.stderr, raw, redacted)
	}
	return result
}

var (
	credentialURLPattern   = regexp.MustCompile("(?i)([a-z][a-z0-9+.-]*://)([^/@\\s]+)@")
	credentialQueryPattern = regexp.MustCompile("(?i)([?&](?:[^=&\\s]*(?:token|password|secret|auth)[^=&\\s]*)=)[^&\\s]+")
)

// redactCredentialText removes inline credentials from Git diagnostics.
func redactCredentialText(text string) string {
	text = credentialURLPattern.ReplaceAllString(text, "${1}redacted@")
	return credentialQueryPattern.ReplaceAllString(text, "${1}redacted")
}
