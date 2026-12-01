package app_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"bygit/internal/app"
)

func TestProjectHistoryExposesMergeParentsAndBranchReferences(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "base.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "feature.txt", "feature\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "feature work")
	feature := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "checkout", main)
	writeFile(t, root, "main.txt", "main\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "main work")
	mainCommit := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	git(t, root, "merge", "--no-ff", "-m", "merge feature", "feature")
	merge := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if err := controller.ShowProjectHistory(context.Background()); err != nil {
		t.Fatal(err)
	}
	var mergeCommit, featureCommit *app.HistoryCommit
	history := controller.Snapshot().History
	for i := range history {
		switch history[i].Hash {
		case merge:
			mergeCommit = &history[i]
		case feature:
			featureCommit = &history[i]
		}
	}
	if mergeCommit == nil || !slices.Equal(mergeCommit.Parents, []string{mainCommit, feature}) {
		t.Fatalf("merge graph commit = %+v, want parents %s and %s", mergeCommit, mainCommit, feature)
	}
	if !slices.Contains(mergeCommit.References, main) {
		t.Fatalf("merge decorations = %v, want current branch %q", mergeCommit.References, main)
	}
	if featureCommit == nil || !slices.Contains(featureCommit.References, "feature") {
		t.Fatalf("feature graph commit = %+v, want feature decoration", featureCommit)
	}
}
