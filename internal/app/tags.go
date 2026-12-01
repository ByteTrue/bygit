package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Tag describes a local Git tag and the commit it peels to.
type Tag struct {
	Name         string
	Object       string
	TargetCommit string
	Annotated    bool
	Subject      string
	TaggerName   string
	TaggerEmail  string
	TaggerDate   time.Time
}

// ListTags reads local tag metadata from Git. It never contacts a remote.
func (c *Controller) ListTags(ctx context.Context) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	tags, err := readTags(ctx, root)
	if err != nil {
		return c.publishHistoryError("Could not list tags", err)
	}
	c.mu.Lock()
	if c.state.Project.Root != root || c.closed {
		c.mu.Unlock()
		return fmt.Errorf("list tags: Project changed")
	}
	c.state.Tags = tags
	c.clearNotificationLocked()
	c.mu.Unlock()
	c.signal()
	return nil
}

// CreateTag creates a lightweight tag for an empty message and an annotated tag otherwise.
// Existing refs are never forced or replaced.
func (c *Controller) CreateTag(ctx context.Context, name, target, message string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if target == "" {
		target = "HEAD"
	}
	if result, err := runGit(ctx, root, "check-ref-format", "refs/tags/"+name); err != nil {
		return c.publishGitError("Could not create tag "+name, result, err)
	}
	args := []string{"tag"}
	if message != "" {
		args = append(args, "--annotate", "--message="+message)
	}
	args = append(args, "--", name, target)
	result, err := runGit(ctx, root, args...)
	if err != nil {
		return c.publishGitError("Could not create tag "+name, result, err)
	}
	tags, err := readTags(ctx, root)
	if err != nil {
		return c.publishHistoryError("Tag created but could not refresh tags", err)
	}
	c.mu.Lock()
	if c.state.Project.Root == root && !c.closed {
		c.state.Tags = tags
		c.clearNotificationLocked()
	}
	c.mu.Unlock()
	c.signal()
	return nil
}

// OpenTag resolves an annotated or lightweight tag and opens its target commit diff.
func (c *Controller) OpenTag(ctx context.Context, name string) error {
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	result, err := runGit(ctx, root, "rev-parse", "--verify", "--end-of-options", "refs/tags/"+name+"^{commit}")
	if err != nil {
		return c.publishGitError("Could not open tag "+name, result, err)
	}
	return c.openCommitDiff(ctx, strings.TrimSpace(result.stdout), "")
}

// LocalTagDeleteConfirmation describes a cancelable local-only deletion.
type LocalTagDeleteConfirmation struct {
	Name   string
	Impact string
	nonce  uint64
}

// RequestDeleteLocalTag creates a pending confirmation without changing any ref.
func (c *Controller) RequestDeleteLocalTag(name string) (LocalTagDeleteConfirmation, error) {
	if strings.TrimSpace(name) == "" {
		return LocalTagDeleteConfirmation{}, fmt.Errorf("delete tag: tag name is required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tagDeleteNonce++
	confirmation := LocalTagDeleteConfirmation{
		Name:   name,
		Impact: fmt.Sprintf("Delete only the local tag %s. Remote tags are never deleted. Cancel is the safe default.", name),
		nonce:  c.tagDeleteNonce,
	}
	c.pendingTagDelete = &confirmation
	return confirmation, nil
}

// CancelDeleteLocalTag invalidates the pending confirmation without running Git.
func (c *Controller) CancelDeleteLocalTag() {
	c.mu.Lock()
	c.pendingTagDelete = nil
	c.mu.Unlock()
}

// ConfirmDeleteLocalTag deletes exactly the confirmed local tag. No remote operation exists here.
func (c *Controller) ConfirmDeleteLocalTag(ctx context.Context, confirmation LocalTagDeleteConfirmation) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingTagDelete
	if pending == nil || pending.nonce != confirmation.nonce || pending.Name != confirmation.Name {
		c.mu.Unlock()
		return fmt.Errorf("delete tag: confirmation is no longer pending")
	}
	c.pendingTagDelete = nil
	root := c.state.Project.Root
	c.mu.Unlock()
	result, err := runGit(ctx, root, "tag", "--delete", "--", confirmation.Name)
	if err != nil {
		return c.publishGitError("Could not delete local tag "+confirmation.Name, result, err)
	}
	tags, err := readTags(ctx, root)
	if err != nil {
		return c.publishHistoryError("Tag deleted but could not refresh tags", err)
	}
	c.mu.Lock()
	if c.state.Project.Root == root && !c.closed {
		c.state.Tags = tags
		c.clearNotificationLocked()
	}
	c.mu.Unlock()
	c.signal()
	return nil
}

// PushTag explicitly pushes one existing local tag without force or automatic remote selection.
func (c *Controller) PushTag(ctx context.Context, remote, name string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if strings.TrimSpace(remote) == "" {
		return fmt.Errorf("push tag: remote is required")
	}
	if result, err := runGit(ctx, root, "check-ref-format", "refs/tags/"+name); err != nil {
		return c.publishGitError("Could not push tag "+name, result, err)
	}
	result, err := runGit(ctx, root, "push", "--", remote, "refs/tags/"+name+":refs/tags/"+name)
	if err != nil {
		return c.publishGitError("Could not push tag "+name+" to "+remote, result, err)
	}
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{Summary: "Pushed tag " + name + " to " + remote, Success: true}, notificationOperation)
	c.mu.Unlock()
	c.signal()
	return nil
}

// ErrNoTagsToPush reports that no remote was contacted because the repository has no local tags.
var ErrNoTagsToPush = errors.New("no tags to push")

// PushAllTagsConfirmation describes an explicit, cancelable push of every local tag.
type PushAllTagsConfirmation struct {
	Remote  string
	Tags    []string
	Impact  string
	nonce   uint64
	root    string
	objects map[string]string
}

// RequestPushAllTags creates a pending all-tags confirmation without contacting a remote.
// It returns ErrNoTagsToPush after publishing an informational result when there is nothing to push.
func (c *Controller) RequestPushAllTags(ctx context.Context, remote string) (PushAllTagsConfirmation, error) {
	remote = strings.TrimSpace(remote)
	if remote == "" {
		return PushAllTagsConfirmation{}, fmt.Errorf("push all tags: remote is required")
	}
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	tags, err := readTagObjects(ctx, root)
	if err != nil {
		return PushAllTagsConfirmation{}, fmt.Errorf("push all tags: %w", err)
	}
	names := make([]string, 0, len(tags))
	objects := make(map[string]string, len(tags))
	for _, tag := range tags {
		names = append(names, tag.Name)
		objects[tag.Name] = tag.Object
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Project.Root != root || c.closed {
		return PushAllTagsConfirmation{}, fmt.Errorf("push all tags: Project changed")
	}
	if len(names) == 0 {
		c.publishNotificationLocked(&Notification{
			Summary: "No tags to push to " + remote,
			Detail:  "There are no local tags. Nothing was sent to the remote.",
			Success: true,
		}, notificationOperation)
		c.signalLocked()
		return PushAllTagsConfirmation{}, fmt.Errorf("%w for %s", ErrNoTagsToPush, remote)
	}
	c.pushAllTagsNonce++
	confirmation := PushAllTagsConfirmation{
		Remote:  remote,
		Tags:    names,
		Impact:  fmt.Sprintf("Push %d local tag(s) to remote %s: %s. Existing remote tags are never overwritten: a tag whose remote target differs is rejected and the push fails. Local tags and branches are not changed. Cancel is the safe default.", len(names), remote, summarizeTagNames(names)),
		nonce:   c.pushAllTagsNonce,
		root:    root,
		objects: objects,
	}
	c.pendingPushAllTags = &confirmation
	return confirmation, nil
}

func tagNames(tags []Tag) []string {
	names := make([]string, 0, len(tags))
	for _, tag := range tags {
		names = append(names, tag.Name)
	}
	return names
}

func summarizeTagNames(names []string) string {
	const limit = 8
	if len(names) <= limit {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s, and %d more", strings.Join(names[:limit], ", "), len(names)-limit)
}

// CancelPushAllTags invalidates the pending all-tags confirmation without network access.
func (c *Controller) CancelPushAllTags() {
	c.mu.Lock()
	c.pendingPushAllTags = nil
	c.mu.Unlock()
}

// ConfirmPushAllTags pushes every local tag to exactly the confirmed remote without force.
func (c *Controller) ConfirmPushAllTags(ctx context.Context, confirmation PushAllTagsConfirmation) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingPushAllTags
	if pending == nil || pending.nonce != confirmation.nonce || pending.root != confirmation.root || pending.Remote != confirmation.Remote || !slices.Equal(pending.Tags, confirmation.Tags) {
		c.mu.Unlock()
		return fmt.Errorf("push all tags: confirmation is no longer pending")
	}
	c.pendingPushAllTags = nil
	root := c.state.Project.Root
	c.mu.Unlock()
	if root != pending.root {
		return fmt.Errorf("push all tags: Project changed since the confirmation was requested")
	}
	tags, err := readTagObjects(ctx, root)
	if err != nil {
		return fmt.Errorf("push all tags: confirm local tags: %w", err)
	}
	if err := validateTagObjects(pending, tags); err != nil {
		return fmt.Errorf("push all tags: %w", err)
	}
	operationCtx, finish := c.beginRemoteOperation(ctx, RemoteOperation{Kind: "push-tags", Remote: confirmation.Remote, Running: true, Progress: "Pushing tags to " + confirmation.Remote + "…"})
	result, err := c.runRemoteGit(operationCtx, root, "push", "--progress", "--tags", "--", confirmation.Remote)
	canceled := operationCtx.Err()
	finish()
	if err != nil {
		if canceled != nil {
			return c.publishRemoteCancellation("Tag push canceled", result, err, canceled)
		}
		return c.publishGitError("Could not push tags to "+confirmation.Remote, result, err)
	}
	c.publishRemoteSuccess("Pushed all tags to "+confirmation.Remote, result)
	return nil
}

// RemoteTagDeleteConfirmation describes an explicit, cancelable remote deletion.
type RemoteTagDeleteConfirmation struct {
	Remote string
	Name   string
	Impact string
	nonce  uint64
}

// RequestDeleteRemoteTag creates a pending remote confirmation without network access.
func (c *Controller) RequestDeleteRemoteTag(remote, name string) (RemoteTagDeleteConfirmation, error) {
	if strings.TrimSpace(remote) == "" || strings.TrimSpace(name) == "" {
		return RemoteTagDeleteConfirmation{}, fmt.Errorf("delete remote tag: remote and tag name are required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.remoteTagDeleteNonce++
	confirmation := RemoteTagDeleteConfirmation{
		Remote: remote, Name: name,
		Impact: fmt.Sprintf("Delete only tag %s from remote %s. The local tag remains. Cancel is the safe default.", name, remote),
		nonce:  c.remoteTagDeleteNonce,
	}
	c.pendingRemoteTagDelete = &confirmation
	return confirmation, nil
}

// CancelDeleteRemoteTag invalidates the pending remote confirmation without network access.
func (c *Controller) CancelDeleteRemoteTag() {
	c.mu.Lock()
	c.pendingRemoteTagDelete = nil
	c.mu.Unlock()
}

// ConfirmDeleteRemoteTag deletes exactly one tag from exactly the confirmed remote.
func (c *Controller) ConfirmDeleteRemoteTag(ctx context.Context, confirmation RemoteTagDeleteConfirmation) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingRemoteTagDelete
	if pending == nil || pending.nonce != confirmation.nonce || pending.Name != confirmation.Name || pending.Remote != confirmation.Remote {
		c.mu.Unlock()
		return fmt.Errorf("delete remote tag: confirmation is no longer pending")
	}
	c.pendingRemoteTagDelete = nil
	root := c.state.Project.Root
	c.mu.Unlock()
	result, err := runGit(ctx, root, "push", "--", confirmation.Remote, ":refs/tags/"+confirmation.Name)
	if err != nil {
		return c.publishGitError("Could not delete tag "+confirmation.Name+" from "+confirmation.Remote, result, err)
	}
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{Summary: "Deleted tag " + confirmation.Name + " from " + confirmation.Remote, Success: true}, notificationOperation)
	c.mu.Unlock()
	c.signal()
	return nil
}

type tagObject struct {
	Name   string
	Object string
}

// readTagObjects records the exact tag refs a push would send: names and object IDs.
func readTagObjects(ctx context.Context, root string) ([]tagObject, error) {
	result, err := runGit(ctx, root, "for-each-ref", "--sort=refname", "--format=%(refname:strip=2) %(objectname)", "refs/tags")
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	lines := strings.Split(strings.TrimSuffix(result.stdout, "\n"), "\n")
	tags := make([]tagObject, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		name, object, ok := strings.Cut(line, " ")
		if !ok || name == "" || object == "" {
			return nil, fmt.Errorf("parse tag object: unexpected line %q", line)
		}
		tags = append(tags, tagObject{Name: name, Object: object})
	}
	return tags, nil
}

func validateTagObjects(pending *PushAllTagsConfirmation, tags []tagObject) error {
	names := make([]string, 0, len(tags))
	objects := make(map[string]string, len(tags))
	for _, tag := range tags {
		names = append(names, tag.Name)
		objects[tag.Name] = tag.Object
	}
	if !slices.Equal(pending.Tags, names) {
		return fmt.Errorf("local tags changed since the confirmation was requested: confirmed %s; now %s", summarizeTagNames(pending.Tags), summarizeTagNames(names))
	}
	for _, name := range pending.Tags {
		if pending.objects[name] != objects[name] {
			return fmt.Errorf("tag %s now points to %s, but the confirmation was for %s; request a new confirmation", name, objects[name], pending.objects[name])
		}
	}
	return nil
}

func readTags(ctx context.Context, root string) ([]Tag, error) {
	format := strings.Join([]string{
		"%(refname:strip=2)", "%(objectname)", "%(objecttype)", "%(*objectname)",
		"%(subject)", "%(taggername)", "%(taggeremail)", "%(taggerdate:iso-strict)",
	}, "%00")
	result, err := runGit(ctx, root, "for-each-ref", "--sort=refname", "--format="+format, "refs/tags")
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	lines := strings.Split(strings.TrimSuffix(result.stdout, "\n"), "\n")
	tags := make([]Tag, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\x00")
		if len(fields) != 8 {
			return nil, fmt.Errorf("parse tag metadata: got %d fields", len(fields))
		}
		tag := Tag{
			Name: fields[0], Object: fields[1], TargetCommit: fields[3],
			Annotated: fields[2] == "tag", Subject: fields[4],
			TaggerName: fields[5], TaggerEmail: fields[6],
		}
		if tag.TargetCommit == "" {
			tag.TargetCommit = tag.Object
		}
		if fields[7] != "" {
			tag.TaggerDate, err = time.Parse(time.RFC3339, fields[7])
			if err != nil {
				return nil, fmt.Errorf("parse tag date for %s: %w", tag.Name, err)
			}
		}
		tags = append(tags, tag)
	}
	return tags, nil
}
