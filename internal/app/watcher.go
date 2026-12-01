package app

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/fsnotify/fsnotify"
)

// ProjectWatcher is the narrow directory-monitoring port used by Controller.
type ProjectWatcher interface {
	Events() <-chan struct{}
	Errors() <-chan error
	Close() error
}

// ProjectWatcherFactory creates a recursive watcher for a Project root.
type ProjectWatcherFactory func(root string) (ProjectWatcher, error)

type fsnotifyProjectWatcher struct {
	watcher *fsnotify.Watcher
	events  chan struct{}
	errors  chan error
	once    sync.Once
	done    chan struct{}
}

func watchProject(root string) (ProjectWatcher, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("create directory watcher: %w", err)
	}
	result := &fsnotifyProjectWatcher{
		watcher: watcher,
		events:  make(chan struct{}, 1),
		errors:  make(chan error, 1),
		done:    make(chan struct{}),
	}
	if err := result.addDirectories(root); err != nil {
		watcher.Close()
		return nil, err
	}
	go result.forward()
	return result, nil
}

func (w *fsnotifyProjectWatcher) Events() <-chan struct{} { return w.events }
func (w *fsnotifyProjectWatcher) Errors() <-chan error    { return w.errors }

func (w *fsnotifyProjectWatcher) Close() error {
	var err error
	w.once.Do(func() {
		close(w.done)
		err = w.watcher.Close()
	})
	return err
}

func (w *fsnotifyProjectWatcher) addDirectories(root string) error {
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		if err := w.watcher.Add(path); err != nil {
			return fmt.Errorf("watch %s: %w", path, err)
		}
		return nil
	})
}

func (w *fsnotifyProjectWatcher) forward() {
	defer close(w.events)
	defer close(w.errors)
	events := w.watcher.Events
	errors := w.watcher.Errors
	for events != nil || errors != nil {
		select {
		case <-w.done:
			return
		case event, ok := <-events:
			if !ok {
				events = nil
				continue
			}
			// macOS reports reads as CHMOD because they update file metadata.
			if event.Op == fsnotify.Chmod {
				continue
			}
			if event.Op.Has(fsnotify.Create) {
				if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
					if err := w.addDirectories(event.Name); err != nil {
						w.reportError(err)
					}
				}
			}
			select {
			case w.events <- struct{}{}:
			default:
			}
		case err, ok := <-errors:
			if !ok {
				errors = nil
				continue
			}
			w.reportError(err)
		}
	}
}

func (w *fsnotifyProjectWatcher) reportError(err error) {
	select {
	case w.errors <- err:
	default:
	}
}
