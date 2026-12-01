package app_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
)

func TestInitializeProjectMakesSourceControlAvailable(t *testing.T) {
	root := t.TempDir()
	controller := app.NewController()

	if err := controller.InitializeProject(context.Background(), root); err != nil {
		t.Fatalf("InitializeProject() error = %v", err)
	}
	project := controller.Snapshot().Project
	if project.Root != root {
		t.Errorf("Project.Root = %q, want %q", project.Root, root)
	}
	if project.RepositoryRoot != root {
		t.Errorf("Project.RepositoryRoot = %q, want %q", project.RepositoryRoot, root)
	}

	sourceControl, err := controller.SourceControl(context.Background())
	if err != nil {
		t.Fatalf("SourceControl() immediately after init error = %v", err)
	}
	if sourceControl.RepositoryRoot != filepath.Clean(root) {
		t.Errorf("SourceControl.RepositoryRoot = %q, want %q", sourceControl.RepositoryRoot, root)
	}
}

func TestCloneProjectOpensClonedRepository(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source")
	if err := os.Mkdir(source, 0o755); err != nil {
		t.Fatal(err)
	}
	runProjectGit(t, source, "init")
	runProjectGit(t, source, "config", "user.name", "bygit tests")
	runProjectGit(t, source, "config", "user.email", "bygit@example.invalid")
	if err := os.WriteFile(filepath.Join(source, "README.md"), []byte("local source\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runProjectGit(t, source, "add", "README.md")
	runProjectGit(t, source, "commit", "-m", "initial")

	destination := filepath.Join(t.TempDir(), "clone")
	controller := app.NewController()
	if err := controller.CloneProject(context.Background(), source, destination); err != nil {
		t.Fatalf("CloneProject() error = %v", err)
	}
	project := controller.Snapshot().Project
	if project.Root != destination || project.RepositoryRoot != destination {
		t.Errorf("Project = %+v, want root and repository %q", project, destination)
	}
	contents, err := os.ReadFile(filepath.Join(destination, "README.md"))
	if err != nil {
		t.Fatalf("read cloned file: %v", err)
	}
	if string(contents) != "local source\n" {
		t.Errorf("cloned README.md = %q, want %q", contents, "local source\n")
	}
	if _, err := controller.SourceControl(context.Background()); err != nil {
		t.Errorf("SourceControl() after clone error = %v", err)
	}
}

func TestOpenProjectFindsEnclosingRepositoryRoot(t *testing.T) {
	repository := t.TempDir()
	runProjectGit(t, repository, "init")
	nested := filepath.Join(repository, "one", "two")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}

	canonicalRepository, err := filepath.EvalSymlinks(repository)
	if err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), nested); err != nil {
		t.Fatalf("OpenProject() error = %v", err)
	}
	project := controller.Snapshot().Project
	if project.Root != nested {
		t.Errorf("Project.Root = %q, want selected directory %q", project.Root, nested)
	}
	if project.RepositoryRoot != canonicalRepository {
		t.Errorf("Project.RepositoryRoot = %q, want enclosing Git root %q", project.RepositoryRoot, canonicalRepository)
	}
	if !project.IsRepository() {
		t.Error("Project.IsRepository() = false, want true")
	}
	sourceControl, err := controller.SourceControl(context.Background())
	if err != nil {
		t.Fatalf("SourceControl() error = %v", err)
	}
	if sourceControl.RepositoryRoot != canonicalRepository {
		t.Errorf("SourceControl.RepositoryRoot = %q, want %q", sourceControl.RepositoryRoot, canonicalRepository)
	}
}

func TestOpenOrdinaryDirectoryDoesNotInitializeRepository(t *testing.T) {
	root := t.TempDir()
	controller := app.NewController()

	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatalf("OpenProject() error = %v", err)
	}
	project := controller.Snapshot().Project
	if project.IsRepository() {
		t.Errorf("Project = %+v, want ordinary directory without repository", project)
	}
	if _, err := os.Stat(filepath.Join(root, ".git")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf(".git Stat() error = %v, want not exist", err)
	}
	if _, err := controller.SourceControl(context.Background()); !errors.Is(err, app.ErrNotRepository) {
		t.Errorf("SourceControl() error = %v, want ErrNotRepository", err)
	}
}

func TestFailedInitializeDoesNotOpenProjectAndReturnsGitDiagnostics(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".git"), []byte("not a repository"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()

	err := controller.InitializeProject(context.Background(), root)
	assertFailedCommandHasNoProject(t, controller, err, "init")
}

func TestFailedCloneDoesNotOpenProjectAndReturnsGitDiagnostics(t *testing.T) {
	source := filepath.Join(t.TempDir(), "missing-source")
	destination := filepath.Join(t.TempDir(), "clone")
	controller := app.NewController()

	err := controller.CloneProject(context.Background(), source, destination)
	assertFailedCommandHasNoProject(t, controller, err, "clone")
}

func assertFailedCommandHasNoProject(t *testing.T, controller *app.Controller, err error, operation string) {
	t.Helper()
	if err == nil {
		t.Fatal("Git command error = nil, want failure")
	}
	var commandError *app.CommandError
	if !errors.As(err, &commandError) {
		t.Fatalf("error type = %T, want *CommandError: %v", err, err)
	}
	if commandError.Operation != operation {
		t.Errorf("CommandError.Operation = %q, want %q", commandError.Operation, operation)
	}
	if strings.TrimSpace(commandError.Output) == "" {
		t.Fatal("CommandError.Output is empty, want complete Git diagnostic")
	}
	if !strings.Contains(err.Error(), commandError.Output) {
		t.Errorf("error %q does not preserve Git output %q", err, commandError.Output)
	}
	if project := controller.Snapshot().Project; project.Root != "" {
		t.Errorf("Project = %+v after failed Git command; want no Project", project)
	}
}

func runProjectGit(t *testing.T, directory string, args ...string) {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = directory
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}
