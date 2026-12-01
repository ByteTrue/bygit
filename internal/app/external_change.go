package app

import (
	"fmt"
	"strings"
	"time"
)

func (c *Controller) startProjectWatcher(root string) {
	c.mu.Lock()
	previous := c.watcher
	c.watcher = nil
	c.state.Watching = false
	c.mu.Unlock()
	if previous != nil {
		_ = previous.Close()
	}

	watcher, err := c.watcherFactory(root)
	c.mu.Lock()
	if c.closed || c.state.Project.Root != root {
		c.mu.Unlock()
		if watcher != nil {
			_ = watcher.Close()
		}
		return
	}
	if err != nil {
		c.state.ExternalChangeNotification = &Notification{
			Summary: "Automatic External Change refresh is unavailable; use Refresh",
			Detail:  err.Error(),
		}
		c.mu.Unlock()
		c.signal()
		return
	}
	c.watcher = watcher
	c.state.Watching = true
	c.wg.Add(1)
	c.mu.Unlock()
	c.signal()
	go c.monitorProjectWatcher(root, watcher)
}

func (c *Controller) monitorProjectWatcher(root string, watcher ProjectWatcher) {
	defer c.wg.Done()
	events := watcher.Events()
	errors := watcher.Errors()
	for events != nil || errors != nil {
		select {
		case <-c.ctx.Done():
			return
		case _, ok := <-events:
			if !ok {
				events = nil
				continue
			}
			c.RefreshProject()
		case err, ok := <-errors:
			if !ok {
				errors = nil
				continue
			}
			c.failProjectWatcher(root, watcher, err)
			return
		}
	}
}

func (c *Controller) failProjectWatcher(root string, watcher ProjectWatcher, err error) {
	c.mu.Lock()
	if c.watcher == watcher && c.state.Project.Root == root {
		c.watcher = nil
		c.state.Watching = false
		c.state.ExternalChangeNotification = &Notification{
			Summary: "Directory monitoring stopped; use Refresh to load External Changes",
			Detail:  err.Error(),
		}
	}
	c.mu.Unlock()
	_ = watcher.Close()
	c.signal()
}

// RefreshProject rereads open documents and Git state without blocking the caller.
func (c *Controller) RefreshProject() {
	c.mu.Lock()
	if c.closed || c.state.Project.Root == "" {
		c.mu.Unlock()
		return
	}
	root := c.state.Project.Root
	canonicalRoot := c.resolvedRoot
	paths := make([]string, 0, len(c.state.Documents))
	for _, document := range c.state.Documents {
		paths = append(paths, document.Path)
	}
	ctx := c.ctx
	c.refreshVersion++
	version := c.refreshVersion
	c.wg.Add(1)
	c.mu.Unlock()

	go func() {
		defer c.wg.Done()
		timer := time.NewTimer(60 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		c.mu.RLock()
		current := !c.closed && c.state.Project.Root == root && version == c.refreshVersion
		c.mu.RUnlock()
		if !current {
			return
		}
		c.RefreshSourceControl()
		contents := make(map[string]string, len(paths))
		for _, path := range paths {
			data, err := readProjectFile(root, canonicalRoot, path)
			if err != nil {
				c.setExternalChangeError(fmt.Sprintf("Could not refresh %s", path), err)
				return
			}
			if err := ctx.Err(); err != nil {
				return
			}
			contents[path] = string(data)
		}

		c.mu.Lock()
		defer c.mu.Unlock()
		if c.closed || c.state.Project.Root != root || version != c.refreshVersion {
			return
		}
		var conflicts []string
		for i, document := range c.state.Documents {
			text, ok := contents[document.Path]
			if !ok || text == c.savedTexts[document.Path] {
				continue
			}
			c.savedTexts[document.Path] = text
			if document.Dirty {
				document.ExternalChangePending = true
				document.Dirty = document.Text != text
				conflicts = append(conflicts, document.Path)
			} else {
				document.Text = text
				document.ExternalChangePending = false
			}
			c.state.Documents[i] = document
			if c.state.Document.Path == document.Path {
				c.state.Document = document
				if !document.Dirty {
					c.setActiveDocumentLocked(document)
				}
			}
		}
		if len(conflicts) > 0 {
			c.state.ExternalChangeNotification = &Notification{
				Summary: "External Change detected; unsaved changes were preserved",
				Detail:  "The file changed on disk. Your editor content was not replaced: " + strings.Join(conflicts, ", "),
			}
		}
		c.signalLocked()
	}()
}

func (c *Controller) setExternalChangeError(summary string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	c.state.ExternalChangeNotification = &Notification{Summary: summary, Detail: err.Error()}
	c.signalLocked()
}
