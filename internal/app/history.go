package app

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

// HistoryCommit identifies an immutable commit and its human-readable metadata.
type HistoryCommit struct {
	Hash       string
	Subject    string
	Author     string
	Date       string
	Parents    []string
	References []string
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
		return c.publishHistoryError(KeyCouldNotReadCommitHistory, err)
	}
	c.mu.Lock()
	if root != c.state.Project.Root || c.closed {
		c.mu.Unlock()
		return fmt.Errorf("read commit history: Project changed")
	}
	c.state.History = commits
	c.state.HistoryPath = path
	c.state.HistoryGraph = BuildHistoryGraph(commits)
	if c.state.HistorySelection != "" && !historyContains(commits, c.state.HistorySelection) {
		c.state.HistorySelection = ""
	}
	c.clearNotificationLocked()
	c.mu.Unlock()
	c.signal()
	return nil
}

// SelectHistoryCommit marks one loaded commit as the selected graph node.
func (c *Controller) SelectHistoryCommit(commit string) error {
	c.mu.Lock()
	found := false
	for _, candidate := range c.state.History {
		if candidate.Hash == commit {
			found = true
			break
		}
	}
	if !found {
		c.mu.Unlock()
		return fmt.Errorf("select history commit: %q is not in the loaded history", commit)
	}
	c.state.HistorySelection = commit
	c.mu.Unlock()
	c.signal()
	return nil
}

func historyContains(commits []HistoryCommit, commit string) bool {
	for _, candidate := range commits {
		if candidate.Hash == commit {
			return true
		}
	}
	return false
}

// FileVersion is immutable historical content, separate from editable documents.
type FileVersion struct {
	Commit string
	Path   string
	Text   string
}

// CommitDiff is the read-only patch for a project or file history commit or
// for an explicit comparison between two commits.
type CommitDiff struct {
	Commit    string
	Base      string
	BaseLabel string
	MergeBase bool
	Path      string
	Patch     string
	Files     []CommitFileDiff
}

// ShowCommitInHistory loads real Git history and selects one commit in it, so
// attribution can jump to the Commit Graph without a separate history view.
func (c *Controller) ShowCommitInHistory(ctx context.Context, commit string) error {
	if err := c.ShowProjectHistory(ctx); err != nil {
		return err
	}
	if err := c.SelectHistoryCommit(commit); err != nil {
		return c.publishHistoryError(KeyCouldNotShowCommitInHistory, err)
	}
	return nil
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
		return c.publishHistoryError(KeyCouldNotOpenHistoricalVersion, gitCommandError(result, err))
	}
	c.mu.Lock()
	if root != c.state.Project.Root || c.closed {
		c.mu.Unlock()
		return fmt.Errorf("open historical version: Project changed")
	}
	c.state.Version = &FileVersion{Commit: commit, Path: path, Text: result.stdout}
	c.state.CommitDiff = nil
	c.state.Blame = nil
	c.state.MultiDiff = nil
	c.clearNotificationLocked()
	c.mu.Unlock()
	c.signal()
	return nil
}

// OpenCommitDiff opens a real Git patch, filtered to the current file history if any.
func (c *Controller) OpenCommitDiff(ctx context.Context, commit string) error {
	c.mu.RLock()
	path := c.state.HistoryPath
	c.mu.RUnlock()
	return c.openCommitDiff(ctx, commit, path)
}

func (c *Controller) openCommitDiff(ctx context.Context, commit, path string) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	result, err := readCommitDiff(ctx, root, commit, path)
	if err != nil {
		return c.publishHistoryError(KeyCouldNotOpenCommitDiff, err)
	}
	c.mu.Lock()
	if root != c.state.Project.Root || c.closed {
		c.mu.Unlock()
		return fmt.Errorf("open commit diff: Project changed")
	}
	for i := range result.Files {
		c.prepareDiffViewLocked(result.Files[i].Diff)
	}
	c.state.CommitDiff = result
	c.state.Blame = nil
	c.state.MultiDiff = nil
	c.state.Version = nil
	c.clearNotificationLocked()
	c.mu.Unlock()
	c.signal()
	return nil
}

func (c *Controller) publishHistoryError(key MessageKey, err error, args ...any) error {
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{Summary: c.textLocked(key, args...), Detail: err.Error()}, notificationOperation)
	c.mu.Unlock()
	c.signal()
	return err
}

func readHistory(ctx context.Context, root, path string) ([]HistoryCommit, error) {
	args := []string{"log", "--format=%H%x00%an%x00%aI%x00%s%x00%P%x00%D%x1e"}
	if path != "" {
		args = append(args, "--follow", "--", path)
	}
	result, err := runGit(ctx, root, args...)
	commits := make([]HistoryCommit, 0)
	if err != nil {
		if strings.Contains(result.stderr, "does not have any commits yet") {
			return commits, nil
		}
		return nil, gitCommandError(result, err)
	}
	for _, record := range strings.Split(result.stdout, "\x1e") {
		record = strings.Trim(record, "\r\n")
		if record == "" {
			continue
		}
		fields := strings.Split(record, "\x00")
		if len(fields) != 6 {
			return nil, fmt.Errorf("parse Git history: malformed commit record")
		}
		commit := HistoryCommit{Hash: fields[0], Author: fields[1], Date: fields[2], Subject: fields[3]}
		if fields[4] != "" {
			commit.Parents = strings.Fields(fields[4])
		}
		if fields[5] != "" {
			for _, reference := range strings.Split(fields[5], ", ") {
				reference = strings.TrimPrefix(reference, "HEAD -> ")
				reference = strings.TrimPrefix(reference, "tag: ")
				commit.References = append(commit.References, reference)
			}
		}
		commits = append(commits, commit)
	}
	return commits, nil
}
