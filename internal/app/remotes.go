package app

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// Remote describes a named Git synchronization target.
type Remote struct {
	Name    string
	URL     string
	PushURL string
}

// AddRemote adds a named target through system Git and refreshes Source Control.
func (c *Controller) AddRemote(ctx context.Context, name, url string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	result, err := runGit(ctx, root, "remote", "add", "--", name, url)
	result = redactRemoteResult(result, url)
	if err != nil {
		return c.publishGitError("Could not add remote "+name, result, err)
	}
	if err := c.refreshRemotes(ctx, root); err != nil {
		return err
	}
	c.publishRemoteSuccess("Remote "+name+" added", result)
	return nil
}

func (c *Controller) refreshRemotes(ctx context.Context, root string) error {
	remotes, err := readRemotes(ctx, root)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Project.Root != root {
		return fmt.Errorf("refresh remotes: Project changed")
	}
	c.state.Remotes = remotes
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
		Detail:  strings.TrimSpace(result.command + "\n" + result.stdout + result.stderr),
		Success: true,
	}
	c.signalLocked()
	c.mu.Unlock()
}

// RemoveRemote removes a named target and its remote-tracking refs through Git.
func (c *Controller) RemoveRemote(ctx context.Context, name string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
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

// SetRemoteURL changes the fetch URL for a named target.
func (c *Controller) SetRemoteURL(ctx context.Context, name, url string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	result, err := runGit(ctx, root, "remote", "set-url", "--", name, url)
	result = redactRemoteResult(result, url)
	if err != nil {
		return c.publishGitError("Could not update remote "+name, result, err)
	}
	if err := c.refreshRemotes(ctx, root); err != nil {
		return err
	}
	c.publishRemoteSuccess("Remote "+name+" URL updated", result)
	return nil
}

// RenameRemote renames a target; Git also updates refs and upstream config.
func (c *Controller) RenameRemote(ctx context.Context, oldName, newName string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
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
