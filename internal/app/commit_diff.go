package app

import (
	"context"
	"fmt"
	"strings"
)

// CommitFileDiff is one immutable file comparison within a commit.
type CommitFileDiff struct {
	Path    string
	OldPath string
	Status  ChangeStatus
	Diff    *DiffView
}

type commitFileStatus struct {
	path    string
	oldPath string
	status  ChangeStatus
}

func readCommitDiff(ctx context.Context, root, revision, path string) (*CommitDiff, error) {
	resolved, err := runGit(ctx, root, "rev-parse", "--verify", "--end-of-options", revision+"^{commit}")
	if err != nil {
		return nil, gitCommandError(resolved, err)
	}
	commit := strings.TrimSpace(resolved.stdout)
	metadata, err := runGit(ctx, root, "show", "-s", "--format=%P", commit)
	if err != nil {
		return nil, gitCommandError(metadata, err)
	}
	parents := strings.Fields(strings.TrimSpace(metadata.stdout))
	base := ""
	compareBase := ""
	if len(parents) > 0 {
		base, compareBase = parents[0], parents[0]
	} else {
		empty, emptyErr := runGitInput(ctx, root, "", "hash-object", "-t", treeObjectType, "--stdin")
		if emptyErr != nil {
			return nil, gitCommandError(empty, emptyErr)
		}
		compareBase = strings.TrimSpace(empty.stdout)
	}
	return readDiffBetween(ctx, root, commit, base, compareBase, path, "")
}

// readDiffBetween renders the structured read-only diff from compareBase to
// commit. base is the commit shown as the comparison side; it is empty for a
// root commit whose comparison side is Git's empty tree. baseLabel names the
// user-facing comparison side when it is not the commit's parent.
func readDiffBetween(ctx context.Context, root, commit, base, compareBase, path, baseLabel string) (*CommitDiff, error) {
	args := []string{"diff", "--name-status", "-z", "--find-renames", compareBase, commit, "--"}
	listed, err := runGit(ctx, root, args...)
	if err != nil {
		return nil, gitCommandError(listed, err)
	}
	files, err := parseCommitFileStatus(listed.stdout)
	if err != nil {
		return nil, err
	}
	result := &CommitDiff{Commit: commit, Base: base, BaseLabel: baseLabel, Path: path, Files: make([]CommitFileDiff, 0, len(files))}
	for _, file := range files {
		if path != "" && file.path != path && file.oldPath != path {
			continue
		}
		patchArgs := []string{"diff", "--no-ext-diff", "--no-textconv", "--no-color", "--find-renames", "--unified=3", compareBase, commit, "--"}
		if file.oldPath != "" {
			patchArgs = append(patchArgs, file.oldPath)
		}
		patchArgs = append(patchArgs, file.path)
		patch, patchErr := runGit(ctx, root, patchArgs...)
		if patchErr != nil {
			return nil, gitCommandError(patch, patchErr)
		}
		view := &DiffView{Path: file.path, OldPath: file.oldPath, ContextLines: 3}
		if strings.Contains(patch.stdout, "GIT binary patch") || strings.Contains(patch.stdout, "Binary files ") {
			view.Binary = true
		} else {
			if file.status != Added {
				oldPath := file.path
				if file.oldPath != "" {
					oldPath = file.oldPath
				}
				view.OldText, err = readCommitBlob(ctx, root, compareBase, oldPath)
				if err != nil {
					return nil, err
				}
			}
			if file.status != Deleted {
				view.CurrentText, err = readCommitBlob(ctx, root, commit, file.path)
				if err != nil {
					return nil, err
				}
			}
			view.Hunks, err = parseUnifiedDiff(patch.stdout)
			if err != nil {
				return nil, fmt.Errorf("load commit diff for %s: %w", file.path, err)
			}
		}
		result.Files = append(result.Files, CommitFileDiff{Path: file.path, OldPath: file.oldPath, Status: file.status, Diff: view})
		result.Patch += patch.stdout
	}
	return result, nil
}

const treeObjectType = "tree"

func readCommitBlob(ctx context.Context, root, revision, path string) (string, error) {
	result, err := runGit(ctx, root, "show", revision+":"+path)
	if err != nil {
		return "", gitCommandError(result, err)
	}
	return result.stdout, nil
}

func parseCommitFileStatus(output string) ([]commitFileStatus, error) {
	if output == "" {
		return nil, nil
	}
	fields := strings.Split(strings.TrimSuffix(output, "\x00"), "\x00")
	files := make([]commitFileStatus, 0, len(fields)/2)
	for i := 0; i < len(fields); {
		code := fields[i]
		i++
		if code == "" || i >= len(fields) {
			return nil, fmt.Errorf("parse Git commit files: malformed name-status record")
		}
		file := commitFileStatus{status: statusFromCode(code[0])}
		if code[0] == 'R' || code[0] == 'C' {
			if i+1 >= len(fields) {
				return nil, fmt.Errorf("parse Git commit files: incomplete rename record")
			}
			file.oldPath, file.path = fields[i], fields[i+1]
			i += 2
		} else {
			file.path = fields[i]
			i++
		}
		files = append(files, file)
	}
	return files, nil
}
