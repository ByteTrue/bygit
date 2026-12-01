package app

import (
	"context"
	"fmt"
	"slices"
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
	if state.Selected != nil {
		selected := *state.Selected
		state.Selected = &selected
	}
	state.Diff = cloneDiff(state.Diff)
	if state.Notification != nil {
		notification := *state.Notification
		state.Notification = &notification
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
	c.statusVersion++
	c.diffVersion++
	c.refreshVersion++
	c.state.IsRepository = false
	c.state.Loading = false
	c.state.Changes = nil
	c.state.Selected = nil
	c.state.Diff = nil
	c.state.DiffLoading = false
	c.state.Notification = nil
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
	ctx := c.ctx
	c.state.Loading = true
	c.wg.Add(1)
	c.mu.Unlock()
	c.signal()

	go func() {
		defer c.wg.Done()
		result, commandErr := runGit(ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=all")
		changes, parseErr := parseGitStatus(result.stdout)
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.closed || version != c.statusVersion {
			return
		}
		c.state.Loading = false
		c.state.IsRepository = commandErr == nil && parseErr == nil
		if commandErr == nil && parseErr == nil {
			c.state.Changes = changes
			c.state.Notification = nil
		} else {
			err := parseErr
			if commandErr != nil {
				err = gitCommandError(result, commandErr)
			}
			c.state.Notification = &Notification{Summary: "Source Control could not read Git status", Detail: err.Error()}
		}
		c.signalLocked()
	}()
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
	selected := change
	c.state.Selected = &selected
	c.startDiffLoadLocked(false, 3)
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
			c.state.Notification = &Notification{Summary: fmt.Sprintf("Could not load diff for %s", change.Path), Detail: err.Error()}
		} else {
			c.state.Diff = diff
			c.state.Notification = nil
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
	c.startDiffLoadLocked(!c.state.Diff.IgnoreWhitespace, c.state.Diff.ContextLines)
	c.signalLocked()
}

func (c *Controller) ExpandDiffContext() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.state.Selected == nil || c.state.Diff == nil || c.state.Diff.ContextLines > 3 {
		return
	}
	c.startDiffLoadLocked(c.state.Diff.IgnoreWhitespace, 1_000_000)
	c.signalLocked()
}

func (c *Controller) SetDiffLayout(layout DiffLayout) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.state.Diff == nil {
		return
	}
	c.state.Diff.Layout = layout
	c.signalLocked()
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
