package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
)

func initWorktreeRepo(t *testing.T) (parent, root string) {
	t.Helper()
	parent = t.TempDir()
	root = filepath.Join(parent, "repo")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	return parent, root
}

func TestWorktreesListRealMetadataBranchPathAndStatus(t *testing.T) {
	parent, root := initWorktreeRepo(t)
	mainBranch := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "branch", "feature")
	featurePath := filepath.Join(parent, "feature-wt")
	git(t, root, "worktree", "add", featurePath, "feature")
	writeFile(t, featurePath, "dirty.txt", "uncommitted\n")
	git(t, root, "worktree", "lock", "--reason", "held for review", featurePath)

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	worktrees, err := controller.ListWorktrees(context.Background())
	if err != nil {
		t.Fatalf("ListWorktrees: %v", err)
	}
	if len(worktrees) != 2 {
		t.Fatalf("worktrees = %+v, want main and feature", worktrees)
	}
	main, feature := worktrees[0], worktrees[1]
	if !main.Main || !main.Current || main.Branch != mainBranch || main.Dirty || main.Locked {
		t.Fatalf("main worktree = %+v", main)
	}
	if !samePath(feature.Path, featurePath) {
		t.Fatalf("feature path = %q, want %q", feature.Path, featurePath)
	}
	if feature.Branch != "feature" || feature.Main || feature.Current {
		t.Fatalf("feature identity = %+v", feature)
	}
	if !feature.Locked || feature.LockReason != "held for review" {
		t.Fatalf("feature lock = %+v", feature)
	}
	if !feature.Dirty {
		t.Fatalf("feature dirty = %+v", feature)
	}
}

func samePath(a, b string) bool {
	resolvedA, errA := filepath.EvalSymlinks(a)
	resolvedB, errB := filepath.EvalSymlinks(b)
	if errA == nil && errB == nil {
		return resolvedA == resolvedB
	}
	return canonicalTestPath(a) == canonicalTestPath(b)
}

func canonicalTestPath(path string) string {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(absolute))
	if err != nil {
		return filepath.Clean(absolute)
	}
	return filepath.Join(parent, filepath.Base(absolute))
}

func TestAddWorktreeCreatesRealCheckoutAndKeepsOneRoot(t *testing.T) {
	parent, root := initWorktreeRepo(t)
	git(t, root, "branch", "feature")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(parent, "feature-wt")
	worktree, err := controller.AddWorktree(context.Background(), target, "feature")
	if err != nil {
		t.Fatalf("AddWorktree: %v", err)
	}
	if !samePath(worktree.Path, target) || worktree.Branch != "feature" || worktree.Main || worktree.Current || worktree.Dirty {
		t.Fatalf("added worktree = %+v", worktree)
	}
	if _, err := os.Stat(filepath.Join(target, "note.txt")); err != nil {
		t.Fatalf("worktree checkout missing note.txt: %v", err)
	}
	if branch := strings.TrimSpace(git(t, target, "branch", "--show-current")); branch != "feature" {
		t.Fatalf("worktree branch = %q, want feature", branch)
	}
	state := controller.SourceControlState()
	if !samePath(state.Project.Root, root) {
		t.Fatalf("current Project root = %q, want %q", state.Project.Root, root)
	}
	if !samePath(state.Project.RepositoryRoot, root) {
		t.Fatalf("current repository root = %q, want %q", state.Project.RepositoryRoot, root)
	}
}

func TestAddWorktreeRejectsBadPathsAndBranches(t *testing.T) {
	parent, root := initWorktreeRepo(t)
	if err := os.Mkdir(filepath.Join(root, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		path   string
		branch string
		want   string
	}{
		{name: "empty path", path: "", branch: "main", want: "path is required"},
		{name: "relative path", path: "relative-wt", branch: "main", want: "must be absolute"},
		{name: "empty branch", path: filepath.Join(parent, "empty-branch-wt"), want: "branch is required"},
		{name: "missing branch", path: filepath.Join(parent, "missing-branch-wt"), branch: "nope", want: "does not exist"},
		{name: "missing parent", path: filepath.Join(parent, "absent", "wt"), branch: "main", want: "parent directory"},
		{name: "inside project", path: filepath.Join(root, "nested", "wt"), branch: "main", want: "inside the current Project"},
		{name: "path exists", path: filepath.Join(root, "note.txt"), branch: "main", want: "already exists"},
		{name: "branch already checked out", path: filepath.Join(parent, "main-wt"), branch: "main", want: "already used by worktree"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := controller.AddWorktree(context.Background(), test.path, test.branch)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("AddWorktree(%q, %q) error = %v, want %q", test.path, test.branch, err, test.want)
			}
		})
	}
	worktrees, err := controller.ListWorktrees(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(worktrees) != 1 {
		t.Fatalf("worktrees = %+v, want only the main worktree after rejected adds", worktrees)
	}
}

func TestRemoveWorktreeRequiresEligibilityAndCancelFirstConfirmation(t *testing.T) {
	parent, root := initWorktreeRepo(t)
	git(t, root, "branch", "feature")
	featurePath := filepath.Join(parent, "feature-wt")
	git(t, root, "worktree", "add", featurePath, "feature")
	git(t, root, "branch", "dirty")
	dirtyPath := filepath.Join(parent, "dirty-wt")
	git(t, root, "worktree", "add", dirtyPath, "dirty")
	writeFile(t, dirtyPath, "work-in-progress.txt", "keep me\n")
	git(t, root, "branch", "locked")
	lockedPath := filepath.Join(parent, "locked-wt")
	git(t, root, "worktree", "add", lockedPath, "locked")
	git(t, root, "worktree", "lock", "--reason", "review in progress", lockedPath)

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if _, err := controller.RequestRemoveWorktree(ctx, filepath.Join(parent, "never-added")); err == nil || !strings.Contains(err.Error(), "not a worktree") {
		t.Fatalf("unknown path error = %v", err)
	}
	if _, err := controller.RequestRemoveWorktree(ctx, "relative"); err == nil || !strings.Contains(err.Error(), "must be absolute") {
		t.Fatalf("relative path error = %v", err)
	}
	if _, err := controller.RequestRemoveWorktree(ctx, root); err == nil || !strings.Contains(err.Error(), "current Project") {
		t.Fatalf("current Project error = %v", err)
	}
	if _, err := controller.RequestRemoveWorktree(ctx, dirtyPath); err == nil || !strings.Contains(err.Error(), "uncommitted changes") {
		t.Fatalf("dirty worktree error = %v", err)
	}
	if _, err := controller.RequestRemoveWorktree(ctx, lockedPath); err == nil || !strings.Contains(err.Error(), "locked") || !strings.Contains(err.Error(), "review in progress") {
		t.Fatalf("locked worktree error = %v", err)
	}

	first, err := controller.RequestRemoveWorktree(ctx, featurePath)
	if err != nil {
		t.Fatalf("RequestRemoveWorktree: %v", err)
	}
	if !samePath(first.Path, featurePath) || first.Branch != "feature" || !strings.Contains(first.Impact, "Cancel is the safe default") {
		t.Fatalf("confirmation = %+v", first)
	}
	if _, err := os.Stat(featurePath); err != nil {
		t.Fatalf("request removed the worktree: %v", err)
	}
	controller.CancelRemoveWorktree()
	if err := controller.ConfirmRemoveWorktree(ctx, first); err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("confirm after cancel = %v", err)
	}
	if _, err := os.Stat(featurePath); err != nil {
		t.Fatalf("cancelled removal changed the worktree: %v", err)
	}

	stale, err := controller.RequestRemoveWorktree(ctx, featurePath)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := controller.RequestRemoveWorktree(ctx, featurePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmRemoveWorktree(ctx, stale); err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("stale confirmation = %v", err)
	}
	if _, err := os.Stat(featurePath); err != nil {
		t.Fatalf("stale confirmation removed the worktree: %v", err)
	}
	if err := controller.ConfirmRemoveWorktree(ctx, fresh); err != nil {
		t.Fatalf("ConfirmRemoveWorktree: %v", err)
	}
	if _, err := os.Stat(featurePath); !os.IsNotExist(err) {
		t.Fatalf("worktree still exists after removal: %v", err)
	}
	if _, err := os.Stat(dirtyPath); err != nil {
		t.Fatalf("dirty worktree was removed: %v", err)
	}
	if _, err := os.Stat(lockedPath); err != nil {
		t.Fatalf("locked worktree was removed: %v", err)
	}
	if _, err := controller.RequestRemoveWorktree(ctx, featurePath); err == nil || !strings.Contains(err.Error(), "not a worktree") {
		t.Fatalf("removed path error = %v", err)
	}
	git(t, root, "show-ref", "--verify", "refs/heads/feature")
	worktrees, err := controller.ListWorktrees(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(worktrees) != 3 {
		t.Fatalf("worktrees after removal = %+v, want main, dirty and locked", worktrees)
	}
}

func TestRemoveWorktreeRejectsCurrentProjectAndMainFromLinkedWorktree(t *testing.T) {
	parent, root := initWorktreeRepo(t)
	git(t, root, "branch", "feature")
	featurePath := filepath.Join(parent, "feature-wt")
	git(t, root, "worktree", "add", featurePath, "feature")
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), featurePath); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.RequestRemoveWorktree(context.Background(), featurePath); err == nil || !strings.Contains(err.Error(), "current Project") {
		t.Fatalf("linked current Project error = %v", err)
	}
	if _, err := controller.RequestRemoveWorktree(context.Background(), root); err == nil || !strings.Contains(err.Error(), "main worktree") {
		t.Fatalf("main worktree error = %v", err)
	}
}

func TestWorktreesReportMissingCheckoutAndProtectIt(t *testing.T) {
	parent, root := initWorktreeRepo(t)
	git(t, root, "branch", "feature")
	featurePath := filepath.Join(parent, "feature-wt")
	git(t, root, "worktree", "add", featurePath, "feature")
	if err := os.RemoveAll(featurePath); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	worktrees, err := controller.ListWorktrees(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var missing app.Worktree
	for _, worktree := range worktrees {
		if samePath(worktree.Path, featurePath) {
			missing = worktree
		}
	}
	if !missing.Missing || !missing.Prunable || !strings.Contains(missing.PruneReason, "non-existent") {
		t.Fatalf("missing worktree = %+v", missing)
	}
	if _, err := controller.RequestRemoveWorktree(context.Background(), featurePath); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("missing worktree error = %v", err)
	}
}

func TestWorktreesListDetachedAndStatusErrorCheckouts(t *testing.T) {
	parent, root := initWorktreeRepo(t)
	git(t, root, "branch", "feature")
	featurePath := filepath.Join(parent, "feature-wt")
	git(t, root, "worktree", "add", featurePath, "feature")
	detachedPath := filepath.Join(parent, "detached-wt")
	git(t, root, "worktree", "add", "--detach", detachedPath)
	if err := os.WriteFile(filepath.Join(featurePath, ".git"), []byte("not a gitfile\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	worktrees, err := controller.ListWorktrees(context.Background())
	if err != nil {
		t.Fatalf("ListWorktrees: %v", err)
	}
	var feature, detached app.Worktree
	for _, worktree := range worktrees {
		switch {
		case samePath(worktree.Path, featurePath):
			feature = worktree
		case samePath(worktree.Path, detachedPath):
			detached = worktree
		}
	}
	if !detached.Detached || detached.Branch != "" || detached.Main || detached.Current || detached.Missing || detached.Dirty || detached.StatusError != "" {
		t.Fatalf("detached worktree = %+v", detached)
	}
	if feature.StatusError == "" || feature.Dirty || feature.Missing || feature.Prunable || feature.Detached {
		t.Fatalf("status error worktree = %+v", feature)
	}
	if _, err := controller.RequestRemoveWorktree(context.Background(), featurePath); err == nil || !strings.Contains(err.Error(), "could not inspect") {
		t.Fatalf("status error removal = %v", err)
	}
	confirmation, err := controller.RequestRemoveWorktree(context.Background(), detachedPath)
	if err != nil {
		t.Fatalf("detached RequestRemoveWorktree: %v", err)
	}
	if !strings.Contains(confirmation.Impact, "(detached HEAD)") {
		t.Fatalf("detached confirmation = %+v", confirmation)
	}
	controller.CancelRemoveWorktree()
}

func TestAddWorktreeRejectsInvalidBranchNames(t *testing.T) {
	parent, root := initWorktreeRepo(t)
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	for _, branch := range []string{"refs/tags/nope", "-bad"} {
		t.Run(branch, func(t *testing.T) {
			_, err := controller.AddWorktree(context.Background(), filepath.Join(parent, "invalid-wt"), branch)
			if err == nil || !strings.Contains(err.Error(), "not a local branch name") {
				t.Fatalf("AddWorktree(branch %q) error = %v", branch, err)
			}
		})
	}
	t.Run("refs/heads/..", func(t *testing.T) {
		_, err := controller.AddWorktree(context.Background(), filepath.Join(parent, "invalid-wt"), "refs/heads/..")
		if err == nil || !strings.Contains(err.Error(), "does not exist") {
			t.Fatalf("AddWorktree(branch %q) error = %v", "refs/heads/..", err)
		}
	})
	worktrees, err := controller.ListWorktrees(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(worktrees) != 1 {
		t.Fatalf("worktrees = %+v, want only the main worktree after rejected adds", worktrees)
	}
}

func TestConfirmRemoveWorktreeRechecksDirtyAndKeepsBranchCommit(t *testing.T) {
	parent, root := initWorktreeRepo(t)
	git(t, root, "branch", "feature")
	featurePath := filepath.Join(parent, "feature-wt")
	git(t, root, "worktree", "add", featurePath, "feature")
	featureRevision := strings.TrimSpace(git(t, root, "rev-parse", "feature"))

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	confirmation, err := controller.RequestRemoveWorktree(context.Background(), featurePath)
	if err != nil {
		t.Fatalf("RequestRemoveWorktree: %v", err)
	}
	writeFile(t, featurePath, "late-change.txt", "do not lose me\n")
	if err := controller.ConfirmRemoveWorktree(context.Background(), confirmation); err == nil || !strings.Contains(err.Error(), "uncommitted changes") {
		t.Fatalf("confirm after dirtying = %v", err)
	}
	if _, err := os.Stat(filepath.Join(featurePath, "late-change.txt")); err != nil {
		t.Fatalf("dirty worktree was removed: %v", err)
	}
	if err := os.Remove(filepath.Join(featurePath, "late-change.txt")); err != nil {
		t.Fatal(err)
	}
	confirmation, err = controller.RequestRemoveWorktree(context.Background(), featurePath)
	if err != nil {
		t.Fatalf("RequestRemoveWorktree after clean: %v", err)
	}
	if err := controller.ConfirmRemoveWorktree(context.Background(), confirmation); err != nil {
		t.Fatalf("ConfirmRemoveWorktree: %v", err)
	}
	if _, err := os.Stat(featurePath); !os.IsNotExist(err) {
		t.Fatalf("worktree still exists after removal: %v", err)
	}
	if revision := strings.TrimSpace(git(t, root, "rev-parse", "feature")); revision != featureRevision {
		t.Fatalf("feature revision = %q, want %q", revision, featureRevision)
	}
	if subject := strings.TrimSpace(git(t, root, "log", "-1", "--format=%s", "feature")); subject != "base" {
		t.Fatalf("feature commit = %q, want base", subject)
	}
}

func TestWorktreeWindowsDoNotAggregateChanges(t *testing.T) {
	parent, root := initWorktreeRepo(t)
	git(t, root, "branch", "feature")
	featurePath := filepath.Join(parent, "feature-wt")
	git(t, root, "worktree", "add", featurePath, "feature")
	writeFile(t, root, "note.txt", "main change\n")
	writeFile(t, featurePath, "note.txt", "feature change\n")

	mainController := app.NewControllerWithStateDir(t.TempDir())
	defer mainController.Close()
	if err := mainController.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	featureController := app.NewControllerWithStateDir(t.TempDir())
	defer featureController.Close()
	if err := featureController.OpenProject(context.Background(), featurePath); err != nil {
		t.Fatal(err)
	}
	mainController.RefreshSourceControl()
	featureController.RefreshSourceControl()
	mainState := waitForSourceControl(t, mainController, func(state app.SourceControlState) bool {
		return !state.Loading && state.CurrentBranch != ""
	})
	featureState := waitForSourceControl(t, featureController, func(state app.SourceControlState) bool {
		return !state.Loading && state.CurrentBranch != ""
	})
	if !samePath(mainState.Project.Root, root) || !samePath(featureState.Project.Root, featurePath) {
		t.Fatalf("window roots = %q / %q", mainState.Project.Root, featureState.Project.Root)
	}
	if len(mainState.Changes) != 1 || mainState.Changes[0].Path != "note.txt" {
		t.Fatalf("main window changes = %+v", mainState.Changes)
	}
	if len(featureState.Changes) != 1 || featureState.Changes[0].Path != "note.txt" {
		t.Fatalf("feature window changes = %+v", featureState.Changes)
	}
	if err := mainController.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := featureController.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if text := mainController.Snapshot().Document.Text; text != "main change\n" {
		t.Fatalf("main window document = %q", text)
	}
	if text := featureController.Snapshot().Document.Text; text != "feature change\n" {
		t.Fatalf("feature window document = %q", text)
	}
	worktrees, err := mainController.ListWorktrees(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(worktrees) != 2 {
		t.Fatalf("worktree metadata = %+v, want main and feature", worktrees)
	}
}
