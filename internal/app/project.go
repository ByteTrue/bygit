package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var (
	ErrNoProject     = errors.New("no Project is open")
	ErrNotRepository = errors.New("the current Project is not a Git repository")
)

// ProjectState describes the single directory managed by a window.
type ProjectState struct {
	Root           string
	RepositoryRoot string
}

func (p ProjectState) IsRepository() bool { return p.RepositoryRoot != "" }

// SourceControlState describes the repository backing Source Control.
type SourceControlState struct {
	RepositoryRoot string
}

// Controller owns Project behavior independently of the UI toolkit.
type Controller struct {
	mu      sync.RWMutex
	project ProjectState
	git     systemGit
}

func NewController() *Controller { return &Controller{} }

// CurrentProject returns the open Project and whether one is open.
func (c *Controller) CurrentProject() (ProjectState, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.project, c.project.Root != ""
}

// OpenProject opens an existing directory and discovers any enclosing Git root.
func (c *Controller) OpenProject(ctx context.Context, path string) (ProjectState, error) {
	root, err := existingDirectory(path)
	if err != nil {
		return ProjectState{}, err
	}
	return c.openProject(ctx, root)
}

// InitializeProject initializes an existing directory and opens it as the Project.
func (c *Controller) InitializeProject(ctx context.Context, path string) (ProjectState, error) {
	root, err := existingDirectory(path)
	if err != nil {
		return ProjectState{}, err
	}
	if _, err := c.git.run(ctx, root, "init", "init"); err != nil {
		return ProjectState{}, err
	}
	return c.openProject(ctx, root)
}

// CloneProject clones the explicitly requested source and opens the new Project.
func (c *Controller) CloneProject(ctx context.Context, source, destination string) (ProjectState, error) {
	if source == "" {
		return ProjectState{}, errors.New("clone source is required")
	}
	if destination == "" {
		return ProjectState{}, errors.New("clone destination is required")
	}
	root, err := filepath.Abs(destination)
	if err != nil {
		return ProjectState{}, fmt.Errorf("resolve clone destination: %w", err)
	}
	if _, err := c.git.run(ctx, "", "clone", "clone", "--", source, root); err != nil {
		return ProjectState{}, err
	}
	return c.openProject(ctx, filepath.Clean(root))
}

// SourceControl verifies that Source Control can operate on the open Project.
func (c *Controller) SourceControl(ctx context.Context) (SourceControlState, error) {
	project, ok := c.CurrentProject()
	if !ok {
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

func (c *Controller) openProject(ctx context.Context, root string) (ProjectState, error) {
	project := ProjectState{Root: root}
	repositoryRoot, err := c.git.repositoryRoot(ctx, root)
	if err == nil {
		project.RepositoryRoot = repositoryRoot
		if sameDirectory(root, repositoryRoot) {
			project.RepositoryRoot = root
		}
	} else if !errors.Is(err, errNotGitRepository) {
		return ProjectState{}, err
	}
	c.mu.Lock()
	c.project = project
	c.mu.Unlock()
	return project, nil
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
