package app

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

// HistoryCommit identifies an immutable commit and its human-readable metadata.
type HistoryCommit struct {
	Hash    string
	Subject string
	Author  string
	Date    string
}

// ShowProjectHistory loads commits reachable from the current HEAD, newest first.
func (c *Controller) ShowProjectHistory(ctx context.Context) error {
	return c.showHistory(ctx, "")
}

// ShowFileHistory limits real Git history to one Project-relative file.
func (c *Controller) ShowFileHistory(ctx context.Context, path string) error {
	return c.showHistory(ctx, path)
}

func (c *Controller) showHistory(ctx context.Context, path string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if path != "" {
		if _, err := projectPath(root, path); err != nil {
			return err
		}
		path = filepath.ToSlash(filepath.Clean(filepath.FromSlash(path)))
	}
	commits, err := readHistory(ctx, root, path)
	if err != nil {
		return c.publishHistoryError("Could not read commit history", err)
	}
	c.mu.Lock()
	if root != c.state.Project.Root || c.closed {
		c.mu.Unlock()
		return fmt.Errorf("read commit history: Project changed")
	}
	c.state.History = commits
	c.state.HistoryPath = path
	c.clearNotificationLocked()
	c.mu.Unlock()
	c.signal()
	return nil
}

// FileVersion is immutable historical content, separate from editable documents.
type FileVersion struct {
	Commit string
	Path   string
	Text   string
}

// CommitDiff is the read-only patch for a project or file history commit.
type CommitDiff struct {
	Commit string
	Path   string
	Patch  string
}

// OpenHistoryVersion reads a blob without modifying the working tree or editor drafts.
func (c *Controller) OpenHistoryVersion(ctx context.Context, commit, path string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if _, err := projectPath(root, path); err != nil {
		return err
	}
	path = filepath.ToSlash(filepath.Clean(filepath.FromSlash(path)))
	result, err := runGit(ctx, root, "cat-file", "blob", commit+":"+path)
	if err != nil {
		return c.publishHistoryError("Could not open historical version", gitCommandError(result, err))
	}
	c.mu.Lock()
	if root != c.state.Project.Root || c.closed {
		c.mu.Unlock()
		return fmt.Errorf("open historical version: Project changed")
	}
	c.state.Version = &FileVersion{Commit: commit, Path: path, Text: result.stdout}
	c.state.CommitDiff = nil
	c.clearNotificationLocked()
	c.mu.Unlock()
	c.signal()
	return nil
}

// OpenCommitDiff opens a real Git patch, filtered to the current file history if any.
func (c *Controller) OpenCommitDiff(ctx context.Context, commit string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	path := c.state.HistoryPath
	c.mu.RUnlock()
	args := []string{"show", "--format=", "--no-ext-diff", "--no-textconv", "--no-color", "--find-renames", commit, "--"}
	if path != "" {
		args = append(args, path)
	}
	result, err := runGit(ctx, root, args...)
	if err != nil {
		return c.publishHistoryError("Could not open commit diff", gitCommandError(result, err))
	}
	c.mu.Lock()
	if root != c.state.Project.Root || c.closed {
		c.mu.Unlock()
		return fmt.Errorf("open commit diff: Project changed")
	}
	c.state.CommitDiff = &CommitDiff{Commit: commit, Path: path, Patch: result.stdout}
	c.state.Version = nil
	c.clearNotificationLocked()
	c.mu.Unlock()
	c.signal()
	return nil
}

func (c *Controller) publishHistoryError(summary string, err error) error {
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{Summary: summary, Detail: err.Error()}, notificationOperation)
	c.mu.Unlock()
	c.signal()
	return err
}

func readHistory(ctx context.Context, root, path string) ([]HistoryCommit, error) {
	args := []string{"log", "--format=%H%x00%an%x00%aI%x00%s%x1e"}
	if path != "" {
		args = append(args, "--", path)
	}
	result, err := runGit(ctx, root, args...)
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	var commits []HistoryCommit
	for _, record := range strings.Split(result.stdout, "\x1e") {
		record = strings.Trim(record, "\r\n")
		if record == "" {
			continue
		}
		fields := strings.Split(record, "\x00")
		if len(fields) != 4 {
			return nil, fmt.Errorf("parse Git history: malformed commit record")
		}
		commits = append(commits, HistoryCommit{Hash: fields[0], Author: fields[1], Date: fields[2], Subject: fields[3]})
	}
	return commits, nil
}
