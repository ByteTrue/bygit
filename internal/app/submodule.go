package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// SubmoduleState is the visible condition of a Git submodule in Source Control.
type SubmoduleState uint8

const (
	SubmoduleNone SubmoduleState = iota
	SubmoduleClean
	SubmoduleModified
	SubmoduleConflicted
	SubmoduleUninitialized
	SubmoduleMissing
	SubmoduleBroken
)

func (s SubmoduleState) String() string {
	switch s {
	case SubmoduleClean:
		return "Clean"
	case SubmoduleModified:
		return "Modified"
	case SubmoduleConflicted:
		return "Conflicted"
	case SubmoduleUninitialized:
		return "Not initialized"
	case SubmoduleMissing:
		return "Missing"
	case SubmoduleBroken:
		return "Broken"
	default:
		return ""
	}
}

// Label is the user-facing state name.
func (s SubmoduleState) Label() string { return s.String() }

// NeedsAttention reports states that require a repair or update action.
func (s SubmoduleState) NeedsAttention() bool {
	return s == SubmoduleConflicted || s == SubmoduleUninitialized || s == SubmoduleMissing || s == SubmoduleBroken
}

// Submodule is one gitlink recorded by the current Project's repository.
type Submodule struct {
	Path           string
	Name           string
	RecordedCommit string
	CurrentCommit  string
	State          SubmoduleState
	Detail         string
	Resolution     string
}

type gitlink struct {
	Path   string
	Commit string
	Stage  int
}

// loadSubmodules reads the gitlinks and validates each working tree without
// reimplementing Git's submodule rules.
func loadSubmodules(ctx context.Context, root string) ([]Submodule, error) {
	result, err := runGit(ctx, root, "ls-files", "--stage", "-z")
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	gitlinks := parseGitlinks(result.stdout)
	if len(gitlinks) == 0 {
		return nil, nil
	}
	mappings, err := loadSubmoduleMappings(ctx, root)
	if err != nil {
		return nil, err
	}
	byPath := make(map[string][]gitlink)
	paths := make([]string, 0, len(gitlinks))
	for _, link := range gitlinks {
		if _, ok := byPath[link.Path]; !ok {
			paths = append(paths, link.Path)
		}
		byPath[link.Path] = append(byPath[link.Path], link)
	}
	sort.Strings(paths)
	submodules := make([]Submodule, 0, len(paths))
	for _, path := range paths {
		links := byPath[path]
		link := links[0]
		conflicted := false
		for _, candidate := range links {
			if candidate.Stage != 0 {
				conflicted = true
			}
			if candidate.Stage == 2 {
				link = candidate
			}
		}
		submodules = append(submodules, inspectSubmodule(ctx, root, link, conflicted, mappings))
	}
	return submodules, nil
}

func parseGitlinks(output string) []gitlink {
	links := make([]gitlink, 0)
	for _, record := range strings.Split(output, "\x00") {
		if record == "" {
			continue
		}
		metadata, path, ok := strings.Cut(record, "\t")
		if !ok {
			continue
		}
		fields := strings.Fields(metadata)
		if len(fields) < 3 || fields[0] != "160000" {
			continue
		}
		stage, err := strconv.Atoi(fields[2])
		if err != nil {
			continue
		}
		path = filepath.ToSlash(path)
		if path == "" {
			continue
		}
		links = append(links, gitlink{Path: path, Commit: fields[1], Stage: stage})
	}
	sort.Slice(links, func(i, j int) bool { return links[i].Path < links[j].Path })
	return links
}

func loadSubmoduleMappings(ctx context.Context, root string) (map[string]string, error) {
	mappings := make(map[string]string)
	path := filepath.Join(root, ".gitmodules")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return mappings, nil
	} else if err != nil {
		return nil, fmt.Errorf("read .gitmodules: %w", err)
	}
	result, err := runGit(ctx, root, "config", "-f", ".gitmodules", "--get-regexp", `^submodule\..*\.path$`)
	if err != nil {
		// git config exits 1 when the file has no matching entries.
		if result.exitCode == 1 {
			return mappings, nil
		}
		return nil, gitCommandError(result, err)
	}
	for _, line := range strings.Split(result.stdout, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, " ")
		if !ok || !strings.HasPrefix(key, "submodule.") || !strings.HasSuffix(key, ".path") {
			continue
		}
		mappings[strings.TrimSpace(value)] = key
	}
	return mappings, nil
}

func inspectSubmodule(ctx context.Context, root string, link gitlink, conflicted bool, mappings map[string]string) Submodule {
	submodule := Submodule{
		Path:           link.Path,
		Name:           filepath.Base(link.Path),
		RecordedCommit: link.Commit,
	}
	path, err := projectPath(root, link.Path)
	if err != nil {
		submodule.State = SubmoduleBroken
		submodule.Detail = err.Error()
		submodule.Resolution = fmt.Sprintf("Inspect the gitlink for %s and restore a valid submodule path.", link.Path)
		return submodule
	}
	info, statErr := os.Lstat(path)
	if errors.Is(statErr, os.ErrNotExist) {
		submodule.State = SubmoduleMissing
		submodule.Detail = "submodule working tree is missing"
		submodule.Resolution = fmt.Sprintf("Run git submodule update --init -- %s in %s.", link.Path, root)
		return submodule
	}
	if statErr != nil {
		submodule.State = SubmoduleBroken
		submodule.Detail = fmt.Sprintf("inspect submodule path: %v", statErr)
		submodule.Resolution = fmt.Sprintf("Restore access to %s, then run git submodule update --init -- %s in %s.", path, link.Path, root)
		return submodule
	}
	if !info.IsDir() {
		submodule.State = SubmoduleBroken
		submodule.Detail = "submodule path is not a directory"
		submodule.Resolution = fmt.Sprintf("Delete %s, then run git submodule update --init --force -- %s in %s.", path, link.Path, root)
		return submodule
	}
	if _, hasMapping := mappings[link.Path]; !hasMapping {
		submodule.State = SubmoduleBroken
		submodule.Detail = fmt.Sprintf("no .gitmodules mapping found for path %q", link.Path)
		submodule.Resolution = fmt.Sprintf("Restore the .gitmodules entry for %s, then run git submodule update --init -- %s.", link.Path, link.Path)
		return submodule
	}
	if conflicted {
		submodule.State = SubmoduleConflicted
		submodule.Detail = "submodule has unresolved merge conflicts"
		submodule.Resolution = fmt.Sprintf("Resolve the conflict for %s, then commit the updated gitlink.", link.Path)
		return submodule
	}
	if _, err := os.Lstat(filepath.Join(path, ".git")); errors.Is(err, os.ErrNotExist) {
		submodule.State = SubmoduleUninitialized
		submodule.Detail = "submodule is not initialized"
		submodule.Resolution = fmt.Sprintf("Run git submodule update --init -- %s in %s.", link.Path, root)
		return submodule
	}

	current, err := submoduleHead(ctx, path)
	if err != nil {
		submodule.State = SubmoduleBroken
		submodule.Detail = err.Error()
		submodule.Resolution = fmt.Sprintf("Delete %s, then run git submodule update --init --force -- %s in %s.", path, link.Path, root)
		return submodule
	}
	submodule.CurrentCommit = current
	dirty, err := submoduleDirty(ctx, path)
	if err != nil {
		submodule.State = SubmoduleBroken
		submodule.Detail = err.Error()
		submodule.Resolution = fmt.Sprintf("Repair the submodule at %s, then run git submodule update --init --force -- %s in %s.", path, link.Path, root)
		return submodule
	}
	if current != link.Commit {
		submodule.State = SubmoduleModified
		submodule.Detail = "checked out commit differs from the recorded commit"
		return submodule
	}
	if dirty {
		submodule.State = SubmoduleModified
		submodule.Detail = "working tree has uncommitted changes"
		return submodule
	}
	submodule.State = SubmoduleClean
	return submodule
}

func submoduleHead(ctx context.Context, path string) (string, error) {
	result, err := runGit(ctx, path, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", gitCommandError(result, err)
	}
	return strings.TrimSpace(result.stdout), nil
}

func submoduleDirty(ctx context.Context, path string) (bool, error) {
	result, err := runGit(ctx, path, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return false, gitCommandError(result, err)
	}
	return result.stdout != "", nil
}

// SubmoduleProjectRoot validates a submodule checkout and returns its canonical
// directory. Opening that directory as a Project is an independent window; it
// never adds the submodule's changes to the parent Project.
func (c *Controller) SubmoduleProjectRoot(ctx context.Context, relative string) (string, error) {
	c.mu.RLock()
	root := c.state.Project.Root
	repositoryRoot := c.state.Project.RepositoryRoot
	c.mu.RUnlock()
	if root == "" {
		return "", ErrNoProject
	}
	if repositoryRoot == "" {
		return "", ErrNotRepository
	}
	relative = filepath.ToSlash(filepath.Clean(filepath.FromSlash(relative)))
	if relative == "" || relative == "." {
		return "", fmt.Errorf("submodule Project: path is empty")
	}
	if _, err := projectPath(repositoryRoot, relative); err != nil {
		return "", fmt.Errorf("submodule Project: %w", err)
	}
	canonicalRepositoryRoot, err := filepath.EvalSymlinks(repositoryRoot)
	if err != nil {
		return "", fmt.Errorf("submodule Project: resolve repository: %w", err)
	}
	submodules, err := loadSubmodules(ctx, repositoryRoot)
	if err != nil {
		return "", fmt.Errorf("submodule Project: %w", err)
	}
	for _, submodule := range submodules {
		if submodule.Path != relative {
			continue
		}
		switch submodule.State {
		case SubmoduleUninitialized, SubmoduleMissing, SubmoduleBroken:
			detail := submodule.Detail
			if detail == "" {
				detail = submodule.State.Label()
			}
			message := fmt.Sprintf("submodule %s is %s: %s", submodule.Path, strings.ToLower(submodule.State.Label()), detail)
			if submodule.Resolution != "" {
				message += "\n" + submodule.Resolution
			}
			return "", errors.New(message)
		}
		path, err := projectPath(repositoryRoot, submodule.Path)
		if err != nil {
			return "", fmt.Errorf("submodule Project: %w", err)
		}
		canonical, err := filepath.EvalSymlinks(path)
		if err != nil {
			return "", fmt.Errorf("submodule Project: open %s: %w", submodule.Path, err)
		}
		if !pathWithin(canonicalRepositoryRoot, canonical) {
			return "", fmt.Errorf("submodule Project: %s resolves outside the repository", submodule.Path)
		}
		return canonical, nil
	}
	return "", fmt.Errorf("submodule Project: %q is not a submodule of %s", relative, root)
}

func annotateSubmodules(changes []Change, submodules []Submodule) {
	for i := range changes {
		for _, submodule := range submodules {
			if changes[i].Path == submodule.Path {
				changes[i].Submodule = submodule.State
				break
			}
		}
	}
}
