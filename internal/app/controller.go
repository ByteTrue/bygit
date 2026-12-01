package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

// SidebarEntry is the project browser currently selected in the sidebar.
type SidebarEntry uint8

const (
	Explorer SidebarEntry = iota
	SourceControl
)

// SourceControlState is the application state used by the Native UI.
type SourceControlState struct {
	ProjectRoot  string
	Sidebar      SidebarEntry
	IsRepository bool
	Loading      bool
	Changes      []Change
	Selected     *Change
	Diff         *DiffView
	DiffLoading  bool
}

// Controller owns Project behavior. The UI and behavior tests share this seam.
type Controller struct {
	mu            sync.RWMutex
	state         SourceControlState
	closed        bool
	statusVersion uint64
	diffVersion   uint64
	updates       chan struct{}
	ctx           context.Context
	cancel        context.CancelFunc
	wg            sync.WaitGroup
}

// OpenProject opens one local directory without requiring a Git repository.
func OpenProject(root string) (*Controller, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("open project: %w", err)
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return nil, fmt.Errorf("open project: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("open project: %s is not a directory", absolute)
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Controller{
		state:   SourceControlState{ProjectRoot: absolute, Sidebar: Explorer},
		updates: make(chan struct{}, 1),
		ctx:     ctx,
		cancel:  cancel,
	}, nil
}

// SourceControlState returns a snapshot safe to read from any goroutine.
func (c *Controller) SourceControlState() SourceControlState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	state := c.state
	state.Changes = slices.Clone(c.state.Changes)
	if c.state.Selected != nil {
		selected := *c.state.Selected
		state.Selected = &selected
	}
	state.Diff = cloneDiff(c.state.Diff)
	return state
}

// Updates signals a new state snapshot. The channel is coalescing and never blocks a worker.
func (c *Controller) Updates() <-chan struct{} {
	return c.updates
}

// RefreshSourceControl reads real Git status without blocking the UI event loop.
func (c *Controller) RefreshSourceControl() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.statusVersion++
	version := c.statusVersion
	root := c.state.ProjectRoot
	c.state.Loading = true
	c.mu.Unlock()
	c.signal()

	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		result, commandErr := runGit(c.ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=all")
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
		}
		c.signalLocked()
	}()
}

// SelectChange asynchronously loads the selected file's real Git diff.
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

// startDiffLoadLocked starts one generation of background work. c.mu must be held.
func (c *Controller) startDiffLoadLocked(ignoreWhitespace bool, contextLines int) {
	c.diffVersion++
	version := c.diffVersion
	root := c.state.ProjectRoot
	change := *c.state.Selected
	c.state.Diff = nil
	c.state.DiffLoading = true
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		diff, err := loadDiff(c.ctx, root, change, ignoreWhitespace, contextLines)
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.closed || version != c.diffVersion {
			return
		}
		c.state.DiffLoading = false
		if err == nil {
			c.state.Diff = diff
		}
		c.signalLocked()
	}()
}

// ToggleIgnoreWhitespace reloads the selected file using real Git whitespace semantics.
func (c *Controller) ToggleIgnoreWhitespace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.state.Selected == nil || c.state.Diff == nil {
		return
	}
	c.startDiffLoadLocked(!c.state.Diff.IgnoreWhitespace, c.state.Diff.ContextLines)
	c.signalLocked()
}

// ExpandDiffContext reveals the selected file beyond the default three context lines.
func (c *Controller) ExpandDiffContext() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.state.Selected == nil || c.state.Diff == nil || c.state.Diff.ContextLines > 3 {
		return
	}
	c.startDiffLoadLocked(c.state.Diff.IgnoreWhitespace, 1_000_000)
	c.signalLocked()
}

// SetDiffLayout changes presentation without rerunning Git.
func (c *Controller) SetDiffLayout(layout DiffLayout) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.state.Diff == nil {
		return
	}
	c.state.Diff.Layout = layout
	c.signalLocked()
}

func (c *Controller) signal() {
	select {
	case c.updates <- struct{}{}:
	default:
	}
}

func (c *Controller) signalLocked() {
	select {
	case c.updates <- struct{}{}:
	default:
	}
}

func (c *Controller) ShowSourceControl() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.Sidebar = SourceControl
}

func (c *Controller) ShowExplorer() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.Sidebar = Explorer
}

// Close releases background work associated with the Project.
func (c *Controller) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	c.cancel()
	c.mu.Unlock()
	c.wg.Wait()
	c.mu.Lock()
	return nil
}
