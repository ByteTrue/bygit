package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

// SourceControlState is kept as an alias for callers focused on this feature.
type SourceControlState = State

const (
	Explorer      = SidebarExplorer
	SourceControl = SidebarSourceControl
)

// Notification is a lightweight error with optional expandable diagnostics.
type Notification struct {
	Summary string
	Detail  string
	Success bool
}

// notificationSource records which subsystem published State.Notification.
// Background status refreshes are bookkeeping, so they may clear a status
// error they own but must not erase an operation result that raced with them.
type notificationSource uint8

const (
	notificationUnowned notificationSource = iota
	notificationOperation
	notificationStatus
)

// publishNotificationLocked replaces the notification and records its owner.
// c.mu must be held.
func (c *Controller) publishNotificationLocked(notification *Notification, source notificationSource) {
	c.state.Notification = notification
	c.notificationSource = source
}

// clearNotificationLocked removes any notification and its owner. c.mu must be held.
func (c *Controller) clearNotificationLocked() {
	c.state.Notification = nil
	c.notificationSource = notificationUnowned
}

// OpenProject is a convenience constructor; the established Controller seam remains method-based.
func OpenProject(root string) (*Controller, error) {
	controller := NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		return nil, err
	}
	return controller, nil
}

// SourceControlState returns the same immutable-by-copy snapshot as Snapshot.
func (c *Controller) SourceControlState() State {
	return c.Snapshot()
}

func cloneState(state State) State {
	state.Entries = cloneEntries(state.Entries)
	state.Changes = slices.Clone(state.Changes)
	state.Submodules = slices.Clone(state.Submodules)
	state.Stashes = slices.Clone(state.Stashes)
	state.StashChanges = slices.Clone(state.StashChanges)
	if state.SelectedStash != nil {
		selected := *state.SelectedStash
		state.SelectedStash = &selected
	}
	state.Branches = slices.Clone(state.Branches)
	state.Tags = slices.Clone(state.Tags)
	state.Remotes = slices.Clone(state.Remotes)
	state.RemoteBranches = slices.Clone(state.RemoteBranches)
	state.History = slices.Clone(state.History)
	for i := range state.History {
		state.History[i].Parents = slices.Clone(state.History[i].Parents)
		state.History[i].References = slices.Clone(state.History[i].References)
	}
	if state.HistoryGraph != nil {
		graph := *state.HistoryGraph
		graph.Rows = slices.Clone(state.HistoryGraph.Rows)
		for i := range graph.Rows {
			graph.Rows[i].References = slices.Clone(graph.Rows[i].References)
			graph.Rows[i].Edges = slices.Clone(graph.Rows[i].Edges)
		}
		state.HistoryGraph = &graph
	}
	if state.Operation != nil {
		operation := *state.Operation
		state.Operation = &operation
	}
	if state.Version != nil {
		version := *state.Version
		state.Version = &version
	}
	if state.CommitDiff != nil {
		diff := *state.CommitDiff
		diff.Files = slices.Clone(state.CommitDiff.Files)
		for i := range diff.Files {
			diff.Files[i].Diff = cloneDiff(diff.Files[i].Diff)
		}
		state.CommitDiff = &diff
	}
	if state.Selected != nil {
		selected := *state.Selected
		state.Selected = &selected
	}
	if state.MultiDiff != nil {
		multi := *state.MultiDiff
		multi.Files = slices.Clone(state.MultiDiff.Files)
		for i := range multi.Files {
			multi.Files[i].Diff = cloneDiff(multi.Files[i].Diff)
		}
		state.MultiDiff = &multi
	}
	if state.Blame != nil {
		blame := *state.Blame
		blame.Lines = slices.Clone(state.Blame.Lines)
		state.Blame = &blame
	}
	if state.InlineBlame != nil {
		blame := *state.InlineBlame
		blame.Lines = slices.Clone(state.InlineBlame.Lines)
		state.InlineBlame = &blame
	}
	state.Diff = cloneDiff(state.Diff)
	if state.MergeEditor != nil {
		editor := *state.MergeEditor
		editor.Conflicts = slices.Clone(state.MergeEditor.Conflicts)
		state.MergeEditor = &editor
	}
	if state.Notification != nil {
		notification := *state.Notification
		state.Notification = &notification
	}
	if state.RemoteOperation != nil {
		operation := *state.RemoteOperation
		state.RemoteOperation = &operation
	}
	if state.ExternalChangeNotification != nil {
		notification := *state.ExternalChangeNotification
		state.ExternalChangeNotification = &notification
	}
	return state
}

func cloneEntries(entries []Entry) []Entry {
	if entries == nil {
		return nil
	}
	clone := make([]Entry, len(entries))
	for i, entry := range entries {
		clone[i] = entry
		clone[i].Children = cloneEntries(entry.Children)
	}
	return clone
}

func (c *Controller) resetSourceControlLocked() {
	c.pendingDiscard = nil
	c.pendingBranchDelete = nil
	c.pendingRemoteBranchDelete = nil
	c.pendingRebase = nil
	c.pendingRemoteChange = nil
	c.pendingForcePush = nil
	c.pendingWorktreeRemove = nil
	c.pendingWorktreeMigration = nil
	c.pendingUndoCommit = nil
	c.pendingPushAllTags = nil
	c.statusVersion++
	c.diffVersion++
	c.mergeEditorVersion++
	c.refreshVersion++
	c.state.IsRepository = false
	c.state.Loading = false
	c.state.Changes = nil
	c.state.Submodules = nil
	c.state.Stashes = nil
	c.pendingStashDeletion = nil
	c.pendingStashDropAll = nil
	c.pendingMergeFinish = nil
	c.state.SelectedStash = nil
	c.state.StashChanges = nil
	c.state.Branches = nil
	c.state.Remotes = nil
	c.state.RemoteBranches = nil
	c.state.CurrentBranch = ""
	c.state.Merge = MergeState{}
	c.state.History = nil
	c.state.Operation = nil
	c.state.HistoryPath = ""
	c.state.HistoryGraph = nil
	c.state.HistorySelection = ""
	c.state.Version = nil
	c.state.CommitDiff = nil
	c.state.Blame = nil
	c.state.InlineBlame = nil
	c.state.MultiDiff = nil
	c.state.Selected = nil
	c.state.Diff = nil
	c.state.DiffLoading = false
	c.state.MergeEditor = nil
	c.state.MergeEditorLoading = false
	c.clearNotificationLocked()
	c.state.RemoteOperation = nil
	c.state.ExternalChangeNotification = nil
	c.state.Watching = false
}

// Updates signals coalesced background state changes to the desktop adapter.
func (c *Controller) Updates() <-chan struct{} { return c.updates }

func (c *Controller) signal() {
	select {
	case c.updates <- struct{}{}:
	default:
	}
}
func (c *Controller) signalLocked() { c.signal() }

func (c *Controller) ShowSourceControl() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.Sidebar = SidebarSourceControl
	c.signalLocked()
}

func (c *Controller) ShowExplorer() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.Sidebar = SidebarExplorer
	c.signalLocked()
}

// RefreshSourceControl reads real system Git status off the UI event loop.
func (c *Controller) RefreshSourceControl() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.statusVersion++
	version := c.statusVersion
	root := c.state.Project.Root
	submoduleRoot := c.state.Project.RepositoryRoot
	if submoduleRoot == "" {
		submoduleRoot = root
	}
	ctx := c.ctx
	c.state.Loading = true
	c.wg.Add(1)
	c.mu.Unlock()
	c.signal()

	go func() {
		defer c.wg.Done()
		changes, _, statusErr := readSourceControlStatus(ctx, root)
		var mergeState MergeState
		var mergeErr error
		var stashes []Stash
		var branches []Branch
		var currentBranch string
		var submodules []Submodule
		var stashErr, branchErr, submoduleErr error
		var operation *HistoryOperation
		var operationErr error
		var remotes []Remote
		var remoteBranches []RemoteBranch
		var remoteErr, remoteBranchErr error
		if statusErr == nil {
			mergeState, mergeErr = readMergeState(ctx, root)
			stashes, stashErr = loadStashes(ctx, root)
			if stashErr != nil {
				statusErr = stashErr
			}
			branches, currentBranch, branchErr = readBranches(ctx, root)
			operation, operationErr = readHistoryOperation(ctx, root)
			remotes, remoteErr = readRemotes(ctx, root)
			remoteBranches, remoteBranchErr = readRemoteBranches(ctx, root)
			submodules, submoduleErr = loadSubmodules(ctx, submoduleRoot)
			if submoduleErr == nil {
				annotateSubmodules(changes, submodules)
			}
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.closed || version != c.statusVersion {
			return
		}
		c.state.Loading = false
		c.state.IsRepository = statusErr == nil
		if statusErr == nil && branchErr == nil && mergeErr == nil && operationErr == nil && remoteErr == nil && remoteBranchErr == nil {
			c.state.Changes = changes
			c.reconcileMergeEditorLocked()
			c.state.Submodules = submodules
			c.state.Stashes = stashes
			if c.state.SelectedStash != nil && !slices.Contains(stashes, *c.state.SelectedStash) {
				c.stashVersion++
				c.diffVersion++
				c.state.SelectedStash = nil
				c.state.StashChanges = nil
				c.state.Selected = nil
				c.state.Diff = nil
				c.state.DiffLoading = false
			}
			c.state.Branches = branches
			c.state.Remotes = remotes
			c.state.RemoteBranches = remoteBranches
			c.state.CurrentBranch = currentBranch
			c.state.Merge = mergeState
			c.state.Operation = operation
			c.applySubmoduleNotificationLocked(submodules, submoduleErr)
		} else {
			err := statusErr
			if err == nil {
				err = branchErr
			}
			if err == nil {
				err = mergeErr
			}
			if err == nil {
				err = operationErr
			}
			if err == nil {
				err = remoteErr
			}
			if err == nil {
				err = remoteBranchErr
			}
			c.publishNotificationLocked(&Notification{Summary: "Source Control could not read Git status", Detail: err.Error()}, notificationStatus)
		}
		c.signalLocked()
	}()
}

// readSourceControlStatus avoids letting one broken submodule hide every other
// change in the Project. Git still owns the status interpretation; the fallback
// only tells Git to skip submodules.
func readSourceControlStatus(ctx context.Context, root string) ([]Change, gitResult, error) {
	result, commandErr := runGit(ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	changes, parseErr := parseGitStatus(result.stdout)
	if commandErr == nil && parseErr == nil {
		return changes, result, nil
	}
	fallbackResult, fallbackErr := runGit(ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignore-submodules=all")
	fallbackChanges, fallbackParseErr := parseGitStatus(fallbackResult.stdout)
	if fallbackErr == nil && fallbackParseErr == nil {
		return fallbackChanges, fallbackResult, nil
	}
	if commandErr != nil {
		return nil, result, gitCommandError(result, commandErr)
	}
	return nil, result, parseErr
}

func submoduleAttentionNotification(submodules []Submodule) *Notification {
	for _, submodule := range submodules {
		if !submodule.State.NeedsAttention() {
			continue
		}
		detail := fmt.Sprintf("%s: %s", submodule.Path, submodule.Detail)
		if submodule.Resolution != "" {
			detail += "\n" + submodule.Resolution
		}
		return &Notification{Summary: "Some submodules need attention", Detail: detail}
	}
	return nil
}

// applySubmoduleNotificationLocked updates only Source Control-owned
// notifications. Operation diagnostics, such as a failed merge, remain visible
// until the next operation replaces them.
func (c *Controller) applySubmoduleNotificationLocked(submodules []Submodule, submoduleErr error) {
	owned := c.state.Notification == nil ||
		c.state.Notification.Summary == "Source Control could not read Git status" ||
		c.state.Notification.Summary == "Source Control could not read submodules" ||
		c.state.Notification.Summary == "Some submodules need attention"
	if !owned {
		return
	}
	if c.notificationSource != notificationStatus && c.state.Notification != nil {
		return
	}
	if submoduleErr != nil {
		c.publishNotificationLocked(&Notification{Summary: "Source Control could not read submodules", Detail: submoduleErr.Error()}, notificationStatus)
		return
	}
	c.publishNotificationLocked(submoduleAttentionNotification(submodules), notificationStatus)
}

// SelectChange asynchronously loads a selected file's real Git diff.
func (c *Controller) SelectChange(change Change) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	found := false
	for _, candidate := range c.state.Changes {
		if candidate == change {
			found = true
			break
		}
	}
	if !found {
		c.mu.Unlock()
		return
	}
	if c.state.MergeEditor != nil && c.state.MergeEditor.Path != change.Path {
		if c.mergeEditorDirtyLocked() {
			c.publishNotificationLocked(&Notification{
				Summary: "Merge Editor has unsaved changes",
				Detail:  "Save or discard the result for " + c.state.MergeEditor.Path + " before selecting another change.",
			}, notificationOperation)
			c.mu.Unlock()
			c.signal()
			return
		}
		c.mergeEditorVersion++
		c.state.MergeEditor = nil
		c.state.MergeEditorLoading = false
	} else if c.state.MergeEditor == nil && c.state.MergeEditorLoading {
		c.mergeEditorVersion++
		c.state.MergeEditorLoading = false
	}
	selected := change
	c.state.SelectedStash = nil
	c.state.StashChanges = nil
	c.state.Selected = &selected
	c.state.Version = nil
	c.state.CommitDiff = nil
	c.state.Blame = nil
	c.state.MultiDiff = nil
	c.clearNotificationLocked()
	c.startDiffLoadLocked(c.diffIgnoreWhitespace, c.diffContextLines)
	c.mu.Unlock()
	c.signal()
}

// startDiffLoadLocked starts one generation of work. c.mu must be held.
func (c *Controller) startDiffLoadLocked(ignoreWhitespace bool, contextLines int) {
	c.diffVersion++
	version := c.diffVersion
	root := c.state.Project.Root
	change := *c.state.Selected
	ctx := c.ctx
	c.state.Diff = nil
	c.state.DiffLoading = true
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		diff, err := loadDiff(ctx, root, change, ignoreWhitespace, contextLines)
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.closed || version != c.diffVersion {
			return
		}
		c.state.DiffLoading = false
		if err != nil {
			c.publishNotificationLocked(&Notification{Summary: fmt.Sprintf("Could not load diff for %s", change.Path), Detail: err.Error()}, notificationOperation)
		} else {
			c.prepareDiffViewLocked(diff)
			c.state.Diff = diff
			if diff.Editable {
				c.activateDocumentLocked(diff.Path, diff.Area, diff.CurrentText)
				diff.CurrentText = c.state.Document.Text
				diff.Dirty = c.state.Document.Dirty
			}
		}
		c.signalLocked()
	}()
}

func (c *Controller) ToggleIgnoreWhitespace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.state.Selected == nil || c.state.Diff == nil {
		return
	}
	c.diffIgnoreWhitespace = !c.state.Diff.IgnoreWhitespace
	c.startDiffLoadLocked(c.diffIgnoreWhitespace, c.diffContextLines)
	c.signalLocked()
}

func (c *Controller) ExpandDiffContext() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.state.Selected == nil || c.state.Diff == nil || c.state.Diff.ContextLines > 3 {
		return
	}
	c.diffContextLines = 1_000_000
	c.diffExpandUnchanged = true
	c.startDiffLoadLocked(c.diffIgnoreWhitespace, c.diffContextLines)
	c.signalLocked()
}

// effectiveDiffLayoutLocked resolves Automatic against the last pane width the
// desktop reported. c.mu must be held.
func (c *Controller) effectiveDiffLayoutLocked() DiffLayout {
	if c.diffLayout != Automatic {
		return c.diffLayout
	}
	if c.diffViewportWidth > 0 && c.diffViewportWidth < DiffAutoSplitMinWidth {
		return Inline
	}
	return Split
}

// prepareDiffViewLocked applies presentation preferences without changing the
// Git-derived text, hunks, or Snapshot. c.mu must be held.
func (c *Controller) prepareDiffViewLocked(diff *DiffView) {
	if diff == nil {
		return
	}
	c.applyDiffLayoutLocked(diff)
	diff.ExpandUnchanged = c.diffExpandUnchanged
}

// applyDiffLayoutLocked resolves the current preference on one diff and reports
// whether its presentation changed.
func (c *Controller) applyDiffLayoutLocked(diff *DiffView) bool {
	if diff == nil {
		return false
	}
	layout := c.effectiveDiffLayoutLocked()
	automatic := c.diffLayout == Automatic
	if diff.Layout == layout && diff.LayoutAutomatic == automatic {
		return false
	}
	diff.Layout = layout
	diff.LayoutAutomatic = automatic
	return true
}

// applyDiffLayoutToAllLocked refreshes every loaded diff, including read-only
// commit and multi-diff views, after a preference or width change.
func (c *Controller) applyDiffLayoutToAllLocked() bool {
	changed := c.applyDiffLayoutLocked(c.state.Diff)
	if c.state.CommitDiff != nil {
		for i := range c.state.CommitDiff.Files {
			if c.applyDiffLayoutLocked(c.state.CommitDiff.Files[i].Diff) {
				changed = true
			}
		}
	}
	if c.state.MultiDiff != nil {
		for i := range c.state.MultiDiff.Files {
			if c.applyDiffLayoutLocked(c.state.MultiDiff.Files[i].Diff) {
				changed = true
			}
		}
	}
	return changed
}

// SetDiffLayout records an explicit Split or Inline choice, or restores Automatic.
func (c *Controller) SetDiffLayout(layout DiffLayout) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.state.Diff == nil || layout > Automatic {
		return
	}
	c.diffLayout = layout
	c.applyDiffLayoutToAllLocked()
	c.signalLocked()
}

// SetDiffViewportWidth records the rendered diff pane width. It only changes the
// view when the user has left layout on Automatic; width changes never reload Git.
func (c *Controller) SetDiffViewportWidth(width int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || width <= 0 || c.diffViewportWidth == width {
		return
	}
	c.diffViewportWidth = width
	if c.diffLayout != Automatic {
		return
	}
	if c.applyDiffLayoutToAllLocked() {
		c.signalLocked()
	}
}

// SetDiffExpandUnchanged presents or collapses unchanged regions. The full file
// text and parsed hunks stay loaded, so editing and staging are unaffected.
func (c *Controller) SetDiffExpandUnchanged(expand bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.state.Diff == nil {
		return
	}
	c.diffExpandUnchanged = expand
	c.state.Diff.ExpandUnchanged = expand
	c.signalLocked()
}

// SetCommitDiffLayout switches a read-only commit or comparison diff between
// split and inline without re-reading Git objects.
func (c *Controller) SetCommitDiffLayout(layout DiffLayout) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.state.CommitDiff == nil {
		return
	}
	c.diffLayout = layout
	for i := range c.state.CommitDiff.Files {
		if c.state.CommitDiff.Files[i].Diff != nil {
			c.state.CommitDiff.Files[i].Diff.Layout = layout
		}
	}
	c.signalLocked()
}

// StageChange writes the saved working-tree version of one change to the real Git index.
func (c *Controller) StageChange(ctx context.Context, change Change) error {
	if change.Area != WorkingTree && change.Area != Untracked && change.Area != Conflicts {
		return fmt.Errorf("stage change: %s is not a working-tree change", change.Path)
	}
	c.mu.RLock()
	root := c.state.Project.Root
	dirty := c.hasUnsavedLocked(change.Path)
	c.mu.RUnlock()
	if dirty {
		return fmt.Errorf("stage change: %s has unsaved edits; save or keep editing before staging", change.Path)
	}
	if change.Area == Conflicts {
		if path, pathErr := projectPath(root, change.Path); pathErr != nil {
			return pathErr
		} else if contents, readErr := os.ReadFile(path); readErr == nil {
			if _, hasMarkers := parseMergeConflicts(string(contents)); hasMarkers {
				return fmt.Errorf("stage change: resolve conflict markers in %s before marking it resolved", change.Path)
			}
		} else if !errors.Is(readErr, os.ErrNotExist) {
			return fmt.Errorf("stage change: read %s: %w", change.Path, readErr)
		}
	}
	args := []string{"add", "-A", "--"}
	if change.OldPath != "" {
		args = append(args, change.OldPath)
	}
	args = append(args, change.Path)
	result, err := runGit(ctx, root, args...)
	if err != nil {
		return c.publishGitError("Could not stage "+change.Path, result, err)
	}
	return c.refreshSourceControlNow(ctx, &Change{Path: change.Path, Area: Staged})
}

// UnstageChange restores index entries while leaving working-tree bytes untouched.
func (c *Controller) UnstageChange(ctx context.Context, change Change) error {
	if change.Area != Staged {
		return fmt.Errorf("unstage change: %s is not staged", change.Path)
	}
	c.mu.RLock()
	root := c.state.Project.Root
	dirty := c.hasUnsavedLocked(change.Path)
	c.mu.RUnlock()
	if dirty {
		return fmt.Errorf("unstage change: %s has unsaved edits; save or keep editing before unstaging", change.Path)
	}
	args := []string{"reset", "-q", "--"}
	if change.OldPath != "" {
		args = append(args, change.OldPath)
	}
	args = append(args, change.Path)
	result, err := runGit(ctx, root, args...)
	if err != nil {
		return c.publishGitError("Could not unstage "+change.Path, result, err)
	}
	return c.refreshSourceControlNow(ctx, &Change{Path: change.Path, Area: WorkingTree})
}

func (c *Controller) publishGitError(summary string, result gitResult, commandErr error) error {
	err := gitCommandError(result, commandErr)
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{Summary: summary, Detail: err.Error()}, notificationOperation)
	c.mu.Unlock()
	c.signal()
	return err
}

// refreshSourceControlNow synchronously replaces status and selects the resulting change.
func (c *Controller) refreshSourceControlNow(ctx context.Context, preferred *Change) error {
	if preferred == nil {
		return c.refreshSourceControlNowPreferring(ctx)
	}
	return c.refreshSourceControlNowPreferring(ctx, *preferred)
}

// refreshSourceControlNowPreferring replaces status and selects the first
// preferred change that still exists, in preference order.
func (c *Controller) refreshSourceControlNowPreferring(ctx context.Context, preferred ...Change) error {
	c.mu.Lock()
	c.statusVersion++
	root := c.state.Project.Root
	submoduleRoot := c.state.Project.RepositoryRoot
	if submoduleRoot == "" {
		submoduleRoot = root
	}
	c.mu.Unlock()
	changes, _, statusErr := readSourceControlStatus(ctx, root)
	var mergeState MergeState
	var mergeErr error
	var stashes []Stash
	var submodules []Submodule
	var submoduleErr error
	var operation *HistoryOperation
	var operationErr error
	if statusErr == nil {
		mergeState, mergeErr = readMergeState(ctx, root)
		var stashErr error
		stashes, stashErr = loadStashes(ctx, root)
		if stashErr != nil {
			statusErr = stashErr
		} else {
			submodules, submoduleErr = loadSubmodules(ctx, submoduleRoot)
			if submoduleErr == nil {
				annotateSubmodules(changes, submodules)
			}
		}
		operation, operationErr = readHistoryOperation(ctx, root)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if root != c.state.Project.Root || c.closed {
		return fmt.Errorf("refresh Source Control: Project changed")
	}
	c.state.Loading = false
	c.state.IsRepository = statusErr == nil
	if statusErr != nil || mergeErr != nil || operationErr != nil {
		err := statusErr
		if err == nil {
			err = mergeErr
		}
		if err == nil {
			err = operationErr
		}
		c.publishNotificationLocked(&Notification{Summary: "Source Control could not read Git status", Detail: err.Error()}, notificationStatus)
		c.signalLocked()
		return err
	}
	c.state.Changes = changes
	c.reconcileMergeEditorLocked()
	c.state.Submodules = submodules
	c.state.Merge = mergeState
	c.state.Stashes = stashes
	c.state.Operation = operation
	c.applySubmoduleNotificationLocked(submodules, submoduleErr)
	if len(preferred) == 0 && c.state.SelectedStash != nil && slices.Contains(stashes, *c.state.SelectedStash) {
		c.signalLocked()
		return nil
	}
	c.state.SelectedStash = nil
	c.state.StashChanges = nil
	for _, preference := range preferred {
		for _, candidate := range changes {
			matchesArea := candidate.Area == preference.Area || (preference.Area == WorkingTree && candidate.Area == Untracked)
			if candidate.Path == preference.Path && matchesArea {
				selected := candidate
				c.state.Selected = &selected
				c.startDiffLoadLocked(c.diffIgnoreWhitespace, c.diffContextLines)
				c.signalLocked()
				return nil
			}
		}
	}
	c.state.Selected = nil
	c.state.Diff = nil
	c.state.DiffLoading = false
	c.signalLocked()
	return nil
}

// DiscardConfirmation describes irreversible effects before any mutation occurs.
type DiscardConfirmation struct {
	Path   string
	Impact string
	change Change
	nonce  uint64

	selection   *DiffSelection
	expectation diffExpectation
}

// RequestDiscard creates a cancelable confirmation; it never changes Git or files.
func (c *Controller) RequestDiscard(change Change) (DiscardConfirmation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if change.Area != WorkingTree && change.Area != Untracked {
		return DiscardConfirmation{}, fmt.Errorf("discard change: %s is not a working-tree or untracked change", change.Path)
	}
	if c.hasUnsavedLocked(change.Path) {
		return DiscardConfirmation{}, fmt.Errorf("discard change: %s has unsaved edits; save or keep editing before discarding", change.Path)
	}
	impact := fmt.Sprintf("Discard working-tree changes to %s and restore the file from the Git index. This cannot be undone.", change.Path)
	if change.Area == Untracked {
		impact = fmt.Sprintf("Permanently delete untracked file %s. This cannot be undone.", change.Path)
	}
	confirmation := DiscardConfirmation{Path: change.Path, Impact: impact, change: change, nonce: uint64(os.Getpid()) + c.diffVersion + c.statusVersion + 1}
	c.pendingDiscard = &confirmation
	return confirmation, nil
}

func (c *Controller) CancelDiscard() {
	c.mu.Lock()
	c.pendingDiscard = nil
	c.mu.Unlock()
}

// ConfirmDiscard performs only the most recently requested, still-pending discard.
func (c *Controller) ConfirmDiscard(ctx context.Context, confirmation DiscardConfirmation) error {
	c.mu.Lock()
	pending := c.pendingDiscard
	if pending == nil || pending.nonce != confirmation.nonce || pending.change != confirmation.change {
		c.mu.Unlock()
		return fmt.Errorf("discard change: confirmation is no longer pending")
	}
	if c.hasUnsavedLocked(confirmation.Path) {
		c.mu.Unlock()
		return fmt.Errorf("discard change: %s has unsaved edits", confirmation.Path)
	}
	pendingSelection := pending.selection
	pendingExpectation := pending.expectation
	c.pendingDiscard = nil
	root := c.state.Project.Root
	c.mu.Unlock()
	if pendingSelection != nil {
		return c.discardDiffSelection(ctx, confirmation.change, *pendingSelection, pendingExpectation)
	}
	if confirmation.change.Area == Untracked {
		path, err := projectPath(root, confirmation.Path)
		if err != nil {
			return err
		}
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("discard untracked file %s: %w", confirmation.Path, err)
		}
		return c.refreshSourceControlNow(ctx, nil)
	}
	result, err := runGit(ctx, root, "restore", "--worktree", "--", confirmation.Path)
	if err != nil {
		return c.publishGitError("Could not discard "+confirmation.Path, result, err)
	}
	return c.refreshSourceControlNow(ctx, &Change{Path: confirmation.Path, Area: Staged})
}

// EditDiff updates the current side without writing the file.
func (c *Controller) EditDiff(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Diff == nil || !c.state.Diff.Editable {
		return fmt.Errorf("edit diff: no editable diff is open")
	}
	c.state.Diff.CurrentText = text
	c.state.Diff.Dirty = text != c.savedText
	c.state.Document.Text = text
	c.state.Document.Dirty = c.state.Diff.Dirty
	if c.state.Document.Area != Staged {
		for i := range c.state.Documents {
			if c.state.Documents[i].Path == c.state.Document.Path {
				c.state.Documents[i].Text = text
				c.state.Documents[i].Dirty = text != c.savedTexts[c.state.Document.Path]
			}
		}
	}
	c.refreshMergeEditorLocked(c.state.Document.Path)
	return nil
}

func (c *Controller) saveStagedDocument(ctx context.Context, root string, document Document) error {
	mode := "100644"
	entry, err := runGit(ctx, root, "ls-files", "--stage", "--", document.Path)
	if err != nil {
		return gitCommandError(entry, err)
	}
	if fields := strings.Fields(entry.stdout); len(fields) > 0 {
		mode = fields[0]
	}
	hashed, err := runGitInput(ctx, root, document.Text, "hash-object", "-w", "--stdin")
	if err != nil {
		return gitCommandError(hashed, err)
	}
	hash := strings.TrimSpace(hashed.stdout)
	updated, err := runGit(ctx, root, "update-index", "--cacheinfo", mode+","+hash+","+document.Path)
	if err != nil {
		return gitCommandError(updated, err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.completeSaveLocked(document)
	return nil
}

// SaveDiff saves the current side through the same document command as the Text Editor.
func (c *Controller) SaveDiff(ctx context.Context) error {
	if err := c.SaveDocument(ctx); err != nil {
		return err
	}
	c.RefreshSourceControl()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Selected != nil && c.state.Diff != nil {
		c.startDiffLoadLocked(c.diffIgnoreWhitespace, c.diffContextLines)
	}
	return nil
}

// Close cancels and waits for all Source Control work.
func (c *Controller) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	watcher := c.watcher
	c.watcher = nil
	c.state.Watching = false
	c.cancel()
	if c.searchCancel != nil {
		c.searchCancel()
		c.searchCancel = nil
	}
	c.mu.Unlock()
	if watcher != nil {
		_ = watcher.Close()
	}
	c.wg.Wait()
	return nil
}
