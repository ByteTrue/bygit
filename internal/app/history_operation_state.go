package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type HistoryOperationKind string

const (
	OperationCherryPick HistoryOperationKind = "cherry-pick"
	OperationRebase     HistoryOperationKind = "rebase"
)

// HistoryOperation describes a Git history operation awaiting user action.
type HistoryOperation struct {
	Kind    HistoryOperationKind
	Paused  bool
	Commit  string
	Subject string
	Step    int
	Total   int
}

func readHistoryOperation(ctx context.Context, root string) (*HistoryOperation, error) {
	marker, err := historyGitPath(ctx, root, "CHERRY_PICK_HEAD")
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(marker); err == nil {
		return revisionHistoryOperation(ctx, root, OperationCherryPick, "CHERRY_PICK_HEAD")
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	for _, directory := range []struct {
		name              string
		stepFile, endFile string
	}{
		{name: "rebase-merge", stepFile: "msgnum", endFile: "end"},
		{name: "rebase-apply", stepFile: "next", endFile: "last"},
	} {
		path, err := historyGitPath(ctx, root, directory.name)
		if err != nil {
			return nil, err
		}
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			operation, err := revisionHistoryOperation(ctx, root, OperationRebase, "REBASE_HEAD")
			if err != nil {
				return nil, err
			}
			operation.Step, err = readHistoryNumber(filepath.Join(path, directory.stepFile))
			if err != nil {
				return nil, err
			}
			operation.Total, err = readHistoryNumber(filepath.Join(path, directory.endFile))
			if err != nil {
				return nil, err
			}
			return operation, nil
		} else if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	return nil, nil
}

func revisionHistoryOperation(ctx context.Context, root string, kind HistoryOperationKind, revision string) (*HistoryOperation, error) {
	commit, err := runGit(ctx, root, "rev-parse", revision)
	if err != nil {
		return nil, gitCommandError(commit, err)
	}
	show, err := runGit(ctx, root, "show", "-s", "--format=%s", revision)
	if err != nil {
		return nil, gitCommandError(show, err)
	}
	return &HistoryOperation{
		Kind: kind, Paused: true,
		Commit: strings.TrimSpace(commit.stdout), Subject: strings.TrimSpace(show.stdout),
	}, nil
}

func readHistoryNumber(path string) (int, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("read rebase progress: %w", err)
	}
	value, err := strconv.Atoi(strings.TrimSpace(string(contents)))
	if err != nil {
		return 0, fmt.Errorf("read rebase progress: %w", err)
	}
	return value, nil
}

func historyGitPath(ctx context.Context, root, name string) (string, error) {
	result, err := runGit(ctx, root, "rev-parse", "--git-path", name)
	if err != nil {
		return "", gitCommandError(result, err)
	}
	path := strings.TrimSpace(result.stdout)
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	return filepath.Clean(path), nil
}
