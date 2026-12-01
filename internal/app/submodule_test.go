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

func allowLocalSubmoduleTransport(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "protocol.file.allow")
	t.Setenv("GIT_CONFIG_VALUE_0", "always")
}

func newSubmoduleRepository(t *testing.T, parent, name string) string {
	t.Helper()
	root := filepath.Join(parent, name)
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	runProjectGit(t, root, "init")
	runProjectGit(t, root, "config", "user.name", "bygit tests")
	runProjectGit(t, root, "config", "user.email", "bygit@example.invalid")
	if err := os.WriteFile(filepath.Join(root, "content.txt"), []byte("submodule\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runProjectGit(t, root, "add", "content.txt")
	runProjectGit(t, root, "commit", "-m", "initial")
	return root
}

func newSuperprojectWithSubmodule(t *testing.T) (string, string) {
	t.Helper()
	allowLocalSubmoduleTransport(t)
	base := t.TempDir()
	submodule := newSubmoduleRepository(t, base, "sub")
	superproject := filepath.Join(base, "super")
	if err := os.Mkdir(superproject, 0o755); err != nil {
		t.Fatal(err)
	}
	runProjectGit(t, superproject, "init")
	runProjectGit(t, superproject, "config", "user.name", "bygit tests")
	runProjectGit(t, superproject, "config", "user.email", "bygit@example.invalid")
	if err := os.WriteFile(filepath.Join(superproject, "README.md"), []byte("superproject\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runProjectGit(t, superproject, "add", "README.md")
	runProjectGit(t, superproject, "commit", "-m", "initial")
	runProjectGit(t, superproject, "submodule", "add", submodule, "sub")
	runProjectGit(t, superproject, "commit", "-m", "add submodule")
	return superproject, submodule
}

func TestRecursiveCloneObtainsSubmodules(t *testing.T) {
	superproject, _ := newSuperprojectWithSubmodule(t)
	destination := filepath.Join(t.TempDir(), "clone")
	controller := app.NewController()
	defer controller.Close()
	err := controller.CloneProjectWithOptions(context.Background(), app.CloneOptions{
		Source:            superproject,
		Destination:       destination,
		RecurseSubmodules: true,
	})
	if err != nil {
		t.Fatalf("CloneProjectWithOptions() error = %v", err)
	}
	contents, err := os.ReadFile(filepath.Join(destination, "sub", "content.txt"))
	if err != nil {
		t.Fatalf("read cloned submodule file: %v", err)
	}
	if string(contents) != "submodule\n" {
		t.Errorf("cloned submodule content = %q, want %q", contents, "submodule\n")
	}
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Submodules) == 1
	})
	if state.Submodules[0].State != app.SubmoduleClean {
		t.Errorf("cloned submodule state = %v, want clean", state.Submodules[0].State)
	}
}

func TestNonRecursiveCloneLeavesSubmoduleUninitialized(t *testing.T) {
	superproject, _ := newSuperprojectWithSubmodule(t)
	destination := filepath.Join(t.TempDir(), "clone")
	controller := app.NewController()
	defer controller.Close()
	if err := controller.CloneProject(context.Background(), superproject, destination); err != nil {
		t.Fatalf("CloneProject() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(destination, "sub", "content.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("non-recursive clone checked out submodule content: %v", err)
	}
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Submodules) == 1
	})
	submodule := state.Submodules[0]
	if submodule.State != app.SubmoduleUninitialized {
		t.Fatalf("non-recursive clone submodule state = %v, want uninitialized", submodule.State)
	}
	if !strings.Contains(submodule.Resolution, "git submodule update --init") {
		t.Errorf("non-recursive clone resolution = %q, want an init hint", submodule.Resolution)
	}
	if state.Project.Root != destination {
		t.Errorf("cloned Project root = %q, want %q", state.Project.Root, destination)
	}
}

func TestSourceControlExplainsMissingAndUninitializedSubmodules(t *testing.T) {
	superproject, _ := newSuperprojectWithSubmodule(t)
	runProjectGit(t, superproject, "submodule", "deinit", "-f", "--", "sub")
	controller := app.NewController()
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), superproject); err != nil {
		t.Fatalf("OpenProject() error = %v", err)
	}

	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Submodules) == 1
	})
	uninitialized := state.Submodules[0]
	if uninitialized.State != app.SubmoduleUninitialized {
		t.Fatalf("deinitialized submodule state = %v, want uninitialized", uninitialized.State)
	}
	if !strings.Contains(uninitialized.Resolution, "git submodule update --init") {
		t.Errorf("uninitialized resolution = %q, want an init hint", uninitialized.Resolution)
	}

	runProjectGit(t, superproject, "submodule", "update", "--init", "--", "sub")
	if err := os.RemoveAll(filepath.Join(superproject, "sub")); err != nil {
		t.Fatal(err)
	}
	controller.RefreshSourceControl()
	state = waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Submodules) == 1 && state.Submodules[0].State == app.SubmoduleMissing
	})
	missing := state.Submodules[0]
	if missing.Detail == "" {
		t.Error("missing submodule detail is empty")
	}
	if !strings.Contains(missing.Resolution, "git submodule update --init") {
		t.Errorf("missing resolution = %q, want an init hint", missing.Resolution)
	}
}

func TestSubmoduleProjectRootOpensIndependentProject(t *testing.T) {
	superproject, _ := newSuperprojectWithSubmodule(t)
	if err := os.WriteFile(filepath.Join(superproject, "sub", "content.txt"), []byte("dirty\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), superproject); err != nil {
		t.Fatalf("OpenProject() error = %v", err)
	}
	controller.RefreshSourceControl()
	parentState := waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Submodules) == 1 && state.Submodules[0].State == app.SubmoduleModified
	})
	if len(parentState.Changes) != 1 || parentState.Changes[0].Path != "sub" {
		t.Fatalf("parent changes = %#v, want only the submodule gitlink", parentState.Changes)
	}

	path, err := controller.SubmoduleProjectRoot(context.Background(), "sub")
	if err != nil {
		t.Fatalf("SubmoduleProjectRoot() error = %v", err)
	}
	want, err := filepath.EvalSymlinks(filepath.Join(superproject, "sub"))
	if err != nil {
		t.Fatal(err)
	}
	if path != want {
		t.Fatalf("SubmoduleProjectRoot() = %q, want %q", path, want)
	}

	submoduleController := app.NewController()
	defer submoduleController.Close()
	if err := submoduleController.OpenProject(context.Background(), path); err != nil {
		t.Fatalf("OpenProject(submodule) error = %v", err)
	}
	state := submoduleController.SourceControlState()
	if state.Project.Root != path || state.Project.RepositoryRoot != path {
		t.Fatalf("submodule Project = %#v, want its own root %q", state.Project, path)
	}
	submoduleController.RefreshSourceControl()
	state = waitForSourceControl(t, submoduleController, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Changes) == 1
	})
	if state.Changes[0].Path != "content.txt" {
		t.Fatalf("submodule changes = %#v, want its own dirty file", state.Changes)
	}
	parentAfter := controller.SourceControlState()
	if parentAfter.Project.Root != superproject {
		t.Fatalf("parent Project root = %q, want %q", parentAfter.Project.Root, superproject)
	}
	if len(parentAfter.Changes) != 1 || parentAfter.Changes[0].Path != "sub" {
		t.Fatalf("parent changes after opening the submodule = %#v, want only the gitlink", parentAfter.Changes)
	}
	if parentAfter.Submodules[0].State != app.SubmoduleModified {
		t.Fatalf("parent submodule state after opening = %v, want modified", parentAfter.Submodules[0].State)
	}
}

func TestSubmoduleProjectRootExplainsUnusableSubmodule(t *testing.T) {
	superproject, _ := newSuperprojectWithSubmodule(t)
	runProjectGit(t, superproject, "submodule", "deinit", "-f", "--", "sub")
	controller := app.NewController()
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), superproject); err != nil {
		t.Fatalf("OpenProject() error = %v", err)
	}

	_, err := controller.SubmoduleProjectRoot(context.Background(), "sub")
	if err == nil {
		t.Fatal("SubmoduleProjectRoot() error = nil, want an uninitialized submodule error")
	}
	for _, fragment := range []string{"not initialized", "git submodule update --init"} {
		if !strings.Contains(err.Error(), fragment) {
			t.Errorf("error = %q, want %q", err, fragment)
		}
	}
	if _, err := controller.SubmoduleProjectRoot(context.Background(), "README.md"); err == nil || !strings.Contains(err.Error(), "not a submodule") {
		t.Errorf("non-submodule error = %v, want a clear rejection", err)
	}
	if _, err := controller.SubmoduleProjectRoot(context.Background(), "../outside"); err == nil {
		t.Error("path traversal error = nil, want rejection")
	}
}

func TestSourceControlReportsBrokenSubmoduleAndKeepsProjectUsable(t *testing.T) {
	superproject, _ := newSuperprojectWithSubmodule(t)
	gitDirectory := filepath.Join(superproject, "sub", ".git")
	if err := os.RemoveAll(gitDirectory); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(gitDirectory, []byte("not a gitfile\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), superproject); err != nil {
		t.Fatalf("OpenProject() error = %v", err)
	}

	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Submodules) == 1 && state.Submodules[0].State == app.SubmoduleBroken
	})
	if !state.IsRepository {
		t.Fatal("IsRepository = false, want the project to stay usable")
	}
	if state.Notification == nil {
		t.Fatal("Notification = nil, want a submodule problem")
	}
	if state.Notification.Summary == "" || state.Notification.Detail == "" {
		t.Errorf("Notification = %#v, want summary and detail", state.Notification)
	}
	submodule := state.Submodules[0]
	if submodule.Detail == "" {
		t.Error("Submodule.Detail is empty, want the Git failure")
	}
	if submodule.Resolution == "" {
		t.Error("Submodule.Resolution is empty, want a repair hint")
	}
}

func TestSourceControlRecognizesSubmoduleChanges(t *testing.T) {
	superproject, _ := newSuperprojectWithSubmodule(t)
	controller := app.NewController()
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), superproject); err != nil {
		t.Fatalf("OpenProject() error = %v", err)
	}

	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Submodules) == 1 && state.IsRepository
	})
	if state.Submodules[0].Path != "sub" {
		t.Fatalf("submodule path = %q, want %q", state.Submodules[0].Path, "sub")
	}
	if state.Submodules[0].State != app.SubmoduleClean {
		t.Fatalf("initial submodule state = %v, want clean", state.Submodules[0].State)
	}

	if err := os.WriteFile(filepath.Join(superproject, "sub", "content.txt"), []byte("dirty\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller.RefreshSourceControl()
	state = waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Changes) > 0 && state.Changes[0].Submodule == app.SubmoduleModified
	})
	if state.Submodules[0].State != app.SubmoduleModified {
		t.Errorf("dirty submodule state = %v, want modified", state.Submodules[0].State)
	}
	if state.Submodules[0].Detail == "" {
		t.Error("dirty submodule detail is empty, want an understandable reason")
	}
	change := state.Changes[0]
	if change.Path != "sub" {
		t.Errorf("submodule change path = %q, want %q", change.Path, "sub")
	}
	if change.Submodule != app.SubmoduleModified {
		t.Errorf("change.Submodule = %v, want modified", change.Submodule)
	}
}

func TestSourceControlRecognizesSubmoduleCommitChange(t *testing.T) {
	superproject, submodule := newSuperprojectWithSubmodule(t)
	if err := os.WriteFile(filepath.Join(submodule, "next.txt"), []byte("next\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runProjectGit(t, submodule, "add", "next.txt")
	runProjectGit(t, submodule, "commit", "-m", "advance submodule")
	checkout := filepath.Join(superproject, "sub")
	runProjectGit(t, checkout, "fetch", "origin")
	runProjectGit(t, checkout, "checkout", "FETCH_HEAD")

	controller := app.NewController()
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), superproject); err != nil {
		t.Fatalf("OpenProject() error = %v", err)
	}
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Submodules) == 1 && state.Submodules[0].State == app.SubmoduleModified
	})
	if !strings.Contains(state.Submodules[0].Detail, "recorded commit") {
		t.Errorf("submodule detail = %q, want the recorded commit difference", state.Submodules[0].Detail)
	}
	if len(state.Changes) != 1 || state.Changes[0].Path != "sub" || state.Changes[0].Submodule != app.SubmoduleModified {
		t.Fatalf("changes = %#v, want the modified submodule gitlink", state.Changes)
	}
}

func TestSourceControlRecognizesSubmoduleConflict(t *testing.T) {
	superproject, submodule := newSuperprojectWithSubmodule(t)
	checkout := filepath.Join(superproject, "sub")

	runProjectGit(t, submodule, "branch", "base")
	runProjectGit(t, submodule, "checkout", "-b", "other-content")
	if err := os.WriteFile(filepath.Join(submodule, "other.txt"), []byte("other\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runProjectGit(t, submodule, "add", "other.txt")
	runProjectGit(t, submodule, "commit", "-m", "other submodule")
	runProjectGit(t, submodule, "checkout", "base")
	if err := os.WriteFile(filepath.Join(submodule, "base.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runProjectGit(t, submodule, "add", "base.txt")
	runProjectGit(t, submodule, "commit", "-m", "base submodule")

	runProjectGit(t, superproject, "checkout", "-b", "other")
	runProjectGit(t, checkout, "fetch", "origin")
	runProjectGit(t, checkout, "checkout", "origin/other-content")
	runProjectGit(t, superproject, "add", "sub")
	runProjectGit(t, superproject, "commit", "-m", "other gitlink")

	runProjectGit(t, superproject, "checkout", "-b", "base", "HEAD~1")
	runProjectGit(t, checkout, "fetch", "origin")
	runProjectGit(t, checkout, "checkout", "origin/base")
	runProjectGit(t, superproject, "add", "sub")
	runProjectGit(t, superproject, "commit", "-m", "base gitlink")

	merge := exec.Command("git", "merge", "other")
	merge.Dir = superproject
	output, err := merge.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "CONFLICT") {
		t.Fatalf("git merge other = %v\n%s, want a submodule conflict", err, output)
	}

	controller := app.NewController()
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), superproject); err != nil {
		t.Fatalf("OpenProject() error = %v", err)
	}
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading && len(state.Submodules) == 1 && state.Submodules[0].State == app.SubmoduleConflicted
	})
	if len(state.Changes) != 1 || state.Changes[0].Path != "sub" || state.Changes[0].Area != app.Conflicts {
		t.Fatalf("changes = %#v, want the conflicted submodule gitlink", state.Changes)
	}
	if !strings.Contains(state.Submodules[0].Resolution, "Resolve") {
		t.Errorf("conflict resolution = %q, want a resolution hint", state.Submodules[0].Resolution)
	}
}

func TestRecursiveCloneFailureLeavesNoProject(t *testing.T) {
	superproject, _ := newSuperprojectWithSubmodule(t)
	missing := filepath.Join(t.TempDir(), "missing-submodule")
	runProjectGit(t, superproject, "config", "-f", ".gitmodules", "submodule.sub.url", missing)
	runProjectGit(t, superproject, "add", ".gitmodules")
	runProjectGit(t, superproject, "commit", "-m", "break submodule URL")

	controller := app.NewController()
	defer controller.Close()
	err := controller.CloneProjectWithOptions(context.Background(), app.CloneOptions{
		Source:            superproject,
		Destination:       filepath.Join(t.TempDir(), "clone"),
		RecurseSubmodules: true,
	})
	if err == nil {
		t.Fatal("CloneProjectWithOptions() error = nil, want a recursive clone failure")
	}
	var commandError *app.CommandError
	if !errors.As(err, &commandError) || commandError.Operation != "clone" {
		t.Fatalf("error = %v, want a clone CommandError", err)
	}
	if !strings.Contains(commandError.Output, "submodule") {
		t.Errorf("clone output = %q, want the failing submodule", commandError.Output)
	}
	if root := controller.Snapshot().Project.Root; root != "" {
		t.Errorf("Project root = %q, want no Project after a failed recursive clone", root)
	}
}
