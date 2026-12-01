package app

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
)

// StashScope selects which saved changes are included in a new stash.
type StashScope uint8

const (
	StashAll StashScope = iota
	StashStaged
)

// StashOptions describes an explicit system Git stash operation.
type StashOptions struct {
	Message          string
	Scope            StashScope
	IncludeUntracked bool
}

// Stash identifies one recoverable entry in the repository's stash list.
type Stash struct {
	Reference string
	Object    string
	Message   string
}

func loadStashes(ctx context.Context, root string) ([]Stash, error) {
	result, err := runGit(ctx, root, "stash", "list", "--format=%gd%x00%H%x00%s")
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	var stashes []Stash
	for _, line := range strings.Split(strings.TrimSuffix(result.stdout, "\n"), "\n") {
		if line == "" {
			continue
		}
		fields := strings.SplitN(line, "\x00", 3)
		if len(fields) != 3 {
			return nil, fmt.Errorf("parse Git stash list: malformed record %q", line)
		}
		stashes = append(stashes, Stash{Reference: fields[0], Object: fields[1], Message: fields[2]})
	}
	return stashes, nil
}

func loadStashChanges(ctx context.Context, root string, stash Stash) ([]Change, error) {
	result, err := runGit(ctx, root, "stash", "show", "--include-untracked", "--name-status", "-z", stash.Reference)
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	records := strings.Split(result.stdout, "\x00")
	var changes []Change
	for i := 0; i < len(records); i++ {
		status := records[i]
		if status == "" {
			continue
		}
		if i+1 >= len(records) {
			return nil, fmt.Errorf("parse stash changes: status %q has no path", status)
		}
		i++
		path := records[i]
		change := Change{Path: path, Area: Stashed, Status: statusFromCode(status[0])}
		if status[0] == 'R' || status[0] == 'C' {
			if i+1 >= len(records) {
				return nil, fmt.Errorf("parse stash changes: rename %q has no original path", path)
			}
			i++
			change.OldPath = records[i]
		}
		changes = append(changes, change)
	}
	// Untracked entries live in the stash's third parent rather than its main tree.
	for i := range changes {
		probe, probeErr := runGit(ctx, root, "cat-file", "-e", stash.Reference+"^3:"+changes[i].Path)
		changes[i].StashUntracked = probeErr == nil
		if probeErr != nil && probe.exitCode != 1 && probe.exitCode != 128 {
			return nil, gitCommandError(probe, probeErr)
		}
	}
	return changes, nil
}

// SelectStash loads the selected entry's files and opens its first Diff View.
func (c *Controller) SelectStash(stash Stash) {
	c.mu.Lock()
	if c.closed || !slices.Contains(c.state.Stashes, stash) {
		c.mu.Unlock()
		return
	}
	c.stashVersion++
	version := c.stashVersion
	root := c.state.Project.Root
	ctx := c.ctx
	selected := stash
	c.state.SelectedStash = &selected
	c.state.StashChanges = nil
	c.state.Version = nil
	c.state.CommitDiff = nil
	c.state.Selected = nil
	c.state.Diff = nil
	c.state.DiffLoading = true
	c.clearNotificationLocked()
	c.wg.Add(1)
	c.mu.Unlock()
	c.signal()
	go func() {
		defer c.wg.Done()
		changes, err := loadStashChanges(ctx, root, stash)
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.closed || version != c.stashVersion || c.state.SelectedStash == nil || *c.state.SelectedStash != stash {
			return
		}
		c.state.DiffLoading = false
		if err != nil {
			c.publishNotificationLocked(&Notification{Summary: c.textLocked(KeyCouldNotLoadStash, stash.Reference), Detail: err.Error()}, notificationOperation)
			return
		}
		c.state.StashChanges = changes
		if len(changes) > 0 {
			selected := changes[0]
			c.state.Selected = &selected
			c.startStashDiffLoadLocked(c.diffIgnoreWhitespace, c.diffContextLines)
		}
		c.signalLocked()
	}()
}

// SelectStashChange opens an immutable historical Diff View for one stashed file.
func (c *Controller) SelectStashChange(change Change) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.state.SelectedStash == nil || change.Area != Stashed || !slices.Contains(c.state.StashChanges, change) {
		return
	}
	selected := change
	c.state.Version = nil
	c.state.CommitDiff = nil
	c.state.Selected = &selected
	c.clearNotificationLocked()
	c.startStashDiffLoadLocked(c.diffIgnoreWhitespace, c.diffContextLines)
	c.signalLocked()
}

func (c *Controller) startStashDiffLoadLocked(ignoreWhitespace bool, contextLines int) {
	c.diffVersion++
	version := c.diffVersion
	root := c.state.Project.Root
	change := *c.state.Selected
	stash := *c.state.SelectedStash
	ctx := c.ctx
	c.state.Diff = nil
	c.state.DiffLoading = true
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		diff, err := loadStashDiff(ctx, root, stash, change, ignoreWhitespace, contextLines)
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.closed || version != c.diffVersion {
			return
		}
		c.state.DiffLoading = false
		if err != nil {
			c.publishNotificationLocked(&Notification{Summary: c.textLocked(KeyCouldNotLoadStashDiff, change.Path), Detail: err.Error()}, notificationOperation)
		} else {
			c.prepareDiffViewLocked(diff)
			c.state.Diff = diff
		}
		c.signalLocked()
	}()
}

func loadStashDiff(ctx context.Context, root string, stash Stash, change Change, ignoreWhitespace bool, contextLines int) (*DiffView, error) {
	diff := &DiffView{
		Path: change.Path, OldPath: change.OldPath, Area: Stashed,
		IgnoreWhitespace: ignoreWhitespace, ContextLines: contextLines,
	}
	base, target := stash.Reference+"^", stash.Reference
	if change.StashUntracked {
		base = "4b825dc642cb6eb9a060e54bf8d69288fbee4904" // Git's empty tree.
		target = stash.Reference + "^3"
	}
	args := []string{"diff", "--no-ext-diff", "--no-textconv", "--no-color", "--find-renames"}
	if ignoreWhitespace {
		args = append(args, "--ignore-all-space")
	}
	args = append(args, fmt.Sprintf("--unified=%d", contextLines), base, target, "--")
	if change.OldPath != "" {
		args = append(args, change.OldPath)
	}
	args = append(args, change.Path)
	result, err := runGit(ctx, root, args...)
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	if strings.Contains(result.stdout, "GIT binary patch") || strings.Contains(result.stdout, "Binary files ") {
		diff.Binary = true
		return diff, nil
	}
	readBlob := func(revision, path string, missingOK bool) (string, error) {
		blob, blobErr := runGit(ctx, root, "show", revision+":"+path)
		if blobErr != nil {
			if missingOK {
				return "", nil
			}
			return "", gitCommandError(blob, blobErr)
		}
		return blob.stdout, nil
	}
	if change.Status != Added || !change.StashUntracked {
		diff.OldText, err = readBlob(base, change.OldPathOrPath(), change.Status == Added)
	}
	if err == nil && change.Status != Deleted {
		diff.CurrentText, err = readBlob(target, change.Path, false)
	}
	if err != nil {
		return nil, fmt.Errorf("load stash text for %s: %w", change.Path, err)
	}
	hunks, err := parseUnifiedDiff(result.stdout)
	if err != nil {
		return nil, fmt.Errorf("load stash diff for %s: %w", change.Path, err)
	}
	diff.Hunks = hunks
	return diff, nil
}

// CreateStash shelves the selected saved changes and refreshes open files and Source Control.
func (c *Controller) CreateStash(ctx context.Context, options StashOptions) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	unsaved := c.hasAnyUnsavedLocked()
	c.mu.RUnlock()
	if root == "" {
		return ErrNoProject
	}
	if unsaved {
		return fmt.Errorf("create stash: save or keep editing unsaved documents before stashing")
	}
	args := []string{"stash", "push", "--quiet"}
	if options.Message != "" {
		args = append(args, "--message", options.Message)
	}
	switch options.Scope {
	case StashAll:
	case StashStaged:
		args = append(args, "--staged")
	default:
		return fmt.Errorf("create stash: unknown scope %d", options.Scope)
	}
	if options.IncludeUntracked {
		if options.Scope != StashAll {
			return fmt.Errorf("create stash: untracked files can only be included with all changes")
		}
		args = append(args, "--include-untracked")
	}
	result, err := runGit(ctx, root, args...)
	if err != nil {
		return c.publishGitError(KeyCouldNotCreateStash, result, err)
	}
	if err := c.reloadDocumentsAfterStash(ctx, root); err != nil {
		return err
	}
	if err := c.refreshSourceControlNow(ctx, nil); err != nil {
		return err
	}
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{
		Summary: c.textLocked(KeyStashCreated),
		Detail:  strings.TrimSpace(result.command + "\n" + result.stdout + result.stderr),
		Success: true,
	}, notificationOperation)
	c.mu.Unlock()
	c.signal()
	return nil
}

func (c *Controller) hasAnyUnsavedLocked() bool {
	if c.state.Document.Dirty {
		return true
	}
	for _, document := range c.state.Documents {
		if document.Dirty {
			return true
		}
	}
	return len(c.drafts) != 0
}

func (c *Controller) reloadDocumentsAfterStash(ctx context.Context, root string) error {
	c.mu.RLock()
	canonicalRoot := c.resolvedRoot
	paths := make([]string, 0, len(c.state.Documents))
	for _, document := range c.state.Documents {
		if !document.IsText() {
			continue
		}
		paths = append(paths, document.Path)
	}
	c.mu.RUnlock()
	contents := make(map[string]string, len(paths))
	for _, path := range paths {
		data, err := readProjectFile(root, canonicalRoot, path)
		if os.IsNotExist(err) {
			contents[path] = ""
			continue
		}
		if err != nil {
			return fmt.Errorf("reload %s after stash: %w", path, err)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		contents[path] = string(data)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if root != c.state.Project.Root || c.closed {
		return fmt.Errorf("reload documents after stash: Project changed")
	}
	for i, document := range c.state.Documents {
		if !document.IsText() {
			continue
		}
		text, ok := contents[document.Path]
		if !ok {
			continue
		}
		document.Text = text
		document.Dirty = false
		document.ExternalChangePending = false
		c.state.Documents[i] = document
		c.savedTexts[document.Path] = text
		if c.state.Document.Path == document.Path && c.state.Document.Area == WorkingTree {
			c.setActiveDocumentLocked(document)
			c.savedText = text
		}
	}
	return nil
}

// ApplyStash restores saved changes and their index state without dropping the entry.
func (c *Controller) ApplyStash(ctx context.Context, stash Stash) error {
	return c.restoreStash(ctx, stash, false)
}

// PopStash restores saved changes and lets Git drop the entry only after success.
func (c *Controller) PopStash(ctx context.Context, stash Stash) error {
	return c.restoreStash(ctx, stash, true)
}

func (c *Controller) restoreStash(ctx context.Context, stash Stash, pop bool) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	if c.closed || c.state.Project.Root == "" || !slices.Contains(c.state.Stashes, stash) {
		c.mu.Unlock()
		return fmt.Errorf("restore stash: %s is not in the current Project", stash.Reference)
	}
	if c.hasAnyUnsavedLocked() {
		c.mu.Unlock()
		return fmt.Errorf("restore stash: unsaved edits must be saved before applying or popping a stash")
	}
	root := c.state.Project.Root
	c.mu.Unlock()
	command := "apply"
	if pop {
		command = "pop"
	}
	result, commandErr := runGit(ctx, root, "stash", command, "--index", stash.Reference)
	errorKey := KeyCouldNotApplyStash
	if pop {
		errorKey = KeyCouldNotPopStash
	}
	// Git may have restored files and conflict markers even when the command failed.
	reloadErr := c.reloadDocumentsAfterStash(ctx, root)
	refreshErr := c.refreshSourceControlNow(ctx, nil)
	if commandErr != nil {
		if reloadErr != nil {
			commandErr = fmt.Errorf("%w; reload open documents: %v", commandErr, reloadErr)
		}
		if refreshErr != nil {
			commandErr = fmt.Errorf("%w; refresh Source Control: %v", commandErr, refreshErr)
		}
		return c.publishGitError(errorKey, result, commandErr, stash.Reference)
	}
	if reloadErr != nil {
		return reloadErr
	}
	if refreshErr != nil {
		return refreshErr
	}
	summary := c.text(KeyStashApplied)
	if pop {
		summary = c.text(KeyStashPopped)
	}
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{Summary: summary, Detail: strings.TrimSpace(result.command + "\n" + result.stdout + result.stderr), Success: true}, notificationOperation)
	c.mu.Unlock()
	c.signal()
	return nil
}

// StashDeletionConfirmation describes an irreversible drop without changing Git.
type StashDeletionConfirmation struct {
	Reference string
	Impact    string
	stash     Stash
	nonce     uint64
}

// RequestDeleteStash creates a cancelable, default-safe deletion confirmation.
func (c *Controller) RequestDeleteStash(stash Stash) (StashDeletionConfirmation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || !slices.Contains(c.state.Stashes, stash) {
		return StashDeletionConfirmation{}, fmt.Errorf("delete stash: %s is not in the current Project", stash.Reference)
	}
	confirmation := StashDeletionConfirmation{
		Reference: stash.Reference,
		Impact:    c.textLocked(KeyDeleteStashImpact, stash.Reference, stash.Message),
		stash:     stash,
		nonce:     uint64(os.Getpid()) + c.stashVersion + c.statusVersion + c.diffVersion + 1,
	}
	c.pendingStashDeletion = &confirmation
	return confirmation, nil
}

func (c *Controller) CancelDeleteStash() {
	c.mu.Lock()
	c.pendingStashDeletion = nil
	c.mu.Unlock()
}

// ConfirmDeleteStash drops only the exact, still-current entry that was confirmed.
func (c *Controller) ConfirmDeleteStash(ctx context.Context, confirmation StashDeletionConfirmation) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingStashDeletion
	if pending == nil || pending.nonce != confirmation.nonce || pending.stash != confirmation.stash {
		c.mu.Unlock()
		return fmt.Errorf("delete stash: confirmation is no longer pending")
	}
	root := c.state.Project.Root
	c.mu.Unlock()
	stashes, err := loadStashes(ctx, root)
	if err != nil {
		return err
	}
	if !slices.Contains(stashes, confirmation.stash) {
		return fmt.Errorf("delete stash: %s changed; request a new confirmation", confirmation.Reference)
	}
	c.mu.Lock()
	if c.pendingStashDeletion == nil || c.pendingStashDeletion.nonce != confirmation.nonce {
		c.mu.Unlock()
		return fmt.Errorf("delete stash: confirmation is no longer pending")
	}
	c.pendingStashDeletion = nil
	c.mu.Unlock()
	result, err := runGit(ctx, root, "stash", "drop", confirmation.stash.Reference)
	if err != nil {
		return c.publishGitError(KeyCouldNotDeleteStash, result, err, confirmation.Reference)
	}
	if err := c.refreshSourceControlNow(ctx, nil); err != nil {
		return err
	}
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{Summary: c.textLocked(KeyStashDeleted), Detail: strings.TrimSpace(result.command + "\n" + result.stdout + result.stderr), Success: true}, notificationOperation)
	c.mu.Unlock()
	c.signal()
	return nil
}

// StashDropAllConfirmation describes an irreversible deletion of the exact
// stash list the user saw. The private copy prevents a changed list from being
// silently deleted by a stale confirmation.
type StashDropAllConfirmation struct {
	Count   int
	Impact  string
	stashes []Stash
	nonce   uint64
}

// RequestDeleteAllStashes creates a cancelable, default-safe confirmation for
// dropping every stash in the current Project.
func (c *Controller) RequestDeleteAllStashes() (StashDropAllConfirmation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return StashDropAllConfirmation{}, fmt.Errorf("delete all stashes: controller is closed")
	}
	if len(c.state.Stashes) == 0 {
		return StashDropAllConfirmation{}, fmt.Errorf("delete all stashes: there are no stashes to delete")
	}
	stashes := slices.Clone(c.state.Stashes)
	c.stashDropAllNonce++
	impactKey := KeyDeleteAllStashesImpactMany
	if len(stashes) == 1 {
		impactKey = KeyDeleteAllStashesImpactOne
	}
	confirmation := StashDropAllConfirmation{
		Count:   len(stashes),
		Impact:  c.textLocked(impactKey, len(stashes)),
		stashes: stashes,
		nonce:   c.stashDropAllNonce,
	}
	c.pendingStashDropAll = &confirmation
	return confirmation, nil
}

// CancelDeleteAllStashes discards the pending drop-all confirmation.
func (c *Controller) CancelDeleteAllStashes() {
	c.mu.Lock()
	c.pendingStashDropAll = nil
	c.mu.Unlock()
}

// ConfirmDeleteAllStashes drops the exact, still-current stash list. Each entry
// is removed highest-index first so the lower references stay valid. If any
// entry cannot be dropped, the result reports what remains and never claims
// full success.
func (c *Controller) ConfirmDeleteAllStashes(ctx context.Context, confirmation StashDropAllConfirmation) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.Lock()
	pending := c.pendingStashDropAll
	if pending == nil || pending.nonce != confirmation.nonce || pending.Count != confirmation.Count || !slices.Equal(pending.stashes, confirmation.stashes) {
		c.mu.Unlock()
		return fmt.Errorf("delete all stashes: confirmation is no longer pending")
	}
	root := c.state.Project.Root
	c.mu.Unlock()
	current, err := loadStashes(ctx, root)
	if err != nil {
		return err
	}
	if !slices.Equal(current, confirmation.stashes) {
		c.clearPendingStashDropAll(confirmation.nonce)
		return fmt.Errorf("delete all stashes: the stash list changed; request a new confirmation")
	}
	c.mu.Lock()
	if c.pendingStashDropAll == nil || c.pendingStashDropAll.nonce != confirmation.nonce {
		c.mu.Unlock()
		return fmt.Errorf("delete all stashes: confirmation is no longer pending")
	}
	c.pendingStashDropAll = nil
	c.mu.Unlock()
	deleted := 0
	for i := len(confirmation.stashes) - 1; i >= 0; i-- {
		if err := ctx.Err(); err != nil {
			return c.reportStashDropAllFailure(ctx, root, confirmation, deleted, err)
		}
		current, err := loadStashes(ctx, root)
		if err != nil {
			return c.reportStashDropAllFailure(ctx, root, confirmation, deleted, err)
		}
		if !slices.Equal(current, confirmation.stashes[:i+1]) {
			return c.reportStashDropAllFailure(ctx, root, confirmation, deleted, fmt.Errorf("stash list changed before dropping %s", confirmation.stashes[i].Reference))
		}
		result, err := runGit(ctx, root, "stash", "drop", confirmation.stashes[i].Reference)
		if err != nil {
			return c.reportStashDropAllFailure(ctx, root, confirmation, deleted, gitCommandError(result, err))
		}
		deleted++
	}
	if err := c.refreshSourceControlNow(ctx, nil); err != nil {
		return err
	}
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{Summary: c.textLocked(KeyAllStashesDeleted), Detail: c.textLocked(KeyDeletedAllStashEntries, deleted), Success: true}, notificationOperation)
	c.signalLocked()
	c.mu.Unlock()
	return nil
}

func (c *Controller) clearPendingStashDropAll(nonce uint64) {
	c.mu.Lock()
	if c.pendingStashDropAll != nil && c.pendingStashDropAll.nonce == nonce {
		c.pendingStashDropAll = nil
	}
	c.mu.Unlock()
}

func (c *Controller) reportStashDropAllFailure(ctx context.Context, root string, confirmation StashDropAllConfirmation, deleted int, cause error) error {
	refreshCtx := context.WithoutCancel(ctx)
	refreshErr := c.refreshSourceControlNow(refreshCtx, nil)
	remaining, listErr := loadStashes(refreshCtx, root)
	detail := c.text(KeyStashDropAllProgress, deleted, len(confirmation.stashes))
	if listErr != nil {
		detail += " " + c.text(KeyStashListUnavailable)
	} else if len(remaining) > 0 {
		detail += " " + c.text(KeyRemainingStashes, stashDropAllLabels(remaining))
	}
	if refreshErr != nil {
		detail += " " + c.text(KeyRefreshSourceControlError, refreshErr)
	}
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{Summary: c.textLocked(KeyCouldNotDeleteAllStashes), Detail: detail, Success: false}, notificationOperation)
	c.signalLocked()
	c.mu.Unlock()
	return fmt.Errorf("delete all stashes: %s: %w", detail, cause)
}

func stashDropAllLabels(stashes []Stash) string {
	labels := make([]string, 0, len(stashes))
	for _, stash := range stashes {
		labels = append(labels, fmt.Sprintf("%s (%s)", stash.Reference, stash.Message))
	}
	return strings.Join(labels, ", ")
}
