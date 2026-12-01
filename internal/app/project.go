package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var (
	ErrNoProject     = errors.New("no Project is open")
	ErrNotRepository = errors.New("the current Project is not a Git repository")
)

// SourceControlState describes the repository backing Source Control.
type SourceControlState struct {
	RepositoryRoot string
}

// InitializeProject initializes an existing directory and opens it as the Project.
func (c *Controller) InitializeProject(ctx context.Context, path string) error {
	root, err := existingDirectory(path)
	if err != nil {
		return err
	}
	if _, err := c.git.run(ctx, root, "init", "init"); err != nil {
		return err
	}
	return c.OpenProject(ctx, root)
}

// CloneProject clones the explicitly requested source and opens the new Project.
func (c *Controller) CloneProject(ctx context.Context, source, destination string) error {
	if source == "" {
		return errors.New("clone source is required")
	}
	if destination == "" {
		return errors.New("clone destination is required")
	}
	root, err := filepath.Abs(destination)
	if err != nil {
		return fmt.Errorf("resolve clone destination: %w", err)
	}
	if _, err := c.git.run(ctx, "", "clone", "clone", "--", source, root); err != nil {
		return err
	}
	return c.OpenProject(ctx, filepath.Clean(root))
}

// SourceControl verifies that Source Control can operate on the open Project.
func (c *Controller) SourceControl(ctx context.Context) (SourceControlState, error) {
	project := c.Snapshot().Project
	if project.Root == "" {
		return SourceControlState{}, ErrNoProject
	}
	if !project.IsRepository() {
		return SourceControlState{}, ErrNotRepository
	}
	if _, err := c.git.run(ctx, project.RepositoryRoot, "status", "status", "--porcelain=v1", "--untracked-files=all"); err != nil {
		return SourceControlState{}, err
	}
	return SourceControlState{RepositoryRoot: project.RepositoryRoot}, nil
}

func sameDirectory(a, b string) bool {
	resolvedA, errA := filepath.EvalSymlinks(a)
	resolvedB, errB := filepath.EvalSymlinks(b)
	if errA == nil && errB == nil {
		return resolvedA == resolvedB
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

func existingDirectory(path string) (string, error) {
	if path == "" {
		return "", errors.New("Project path is required")
	}
	root, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve Project path: %w", err)
	}
	info, err := os.Stat(root)
	if err != nil {
		return "", fmt.Errorf("open Project: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("open Project: %s is not a directory", root)
	}
	return filepath.Clean(root), nil
}
