package app_test

import (
	"context"
	"strings"
	"testing"

	"bygit/internal/app"
)

func newBranchTestRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init", "-b", "main")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	return root
}

func openBranchTestController(t *testing.T, root string) *app.Controller {
	t.Helper()
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { controller.Close() })
	return controller
}

func currentBranch(t *testing.T, root string) string {
	t.Helper()
	return strings.TrimSpace(git(t, root, "branch", "--show-current"))
}

func branchCommit(t *testing.T, root, ref string) string {
	t.Helper()
	return strings.TrimSpace(git(t, root, "rev-parse", "--verify", ref))
}

func TestCreateBranchSwitchesByDefaultAndCreateOnlyLeavesHead(t *testing.T) {
	root := newBranchTestRepo(t)
	controller := openBranchTestController(t, root)
	base := branchCommit(t, root, "HEAD")

	if err := controller.CreateBranch(context.Background(), "switched", app.BranchCreateOptions{}); err != nil {
		t.Fatalf("CreateBranch default: %v", err)
	}
	if got := currentBranch(t, root); got != "switched" {
		t.Fatalf("default create current branch = %q, want switched", got)
	}
	if got := branchCommit(t, root, "refs/heads/switched"); got != base {
		t.Fatalf("switched ref = %s, want %s", got, base)
	}

	if err := controller.CreateBranch(context.Background(), "created-only", app.BranchCreateOptions{CreateOnly: true}); err != nil {
		t.Fatalf("CreateBranch create-only: %v", err)
	}
	if got := currentBranch(t, root); got != "switched" {
		t.Fatalf("create-only changed current branch to %q", got)
	}
	if got := branchCommit(t, root, "refs/heads/created-only"); got != base {
		t.Fatalf("created-only ref = %s, want %s", got, base)
	}
	state := controller.SourceControlState()
	if state.CurrentBranch != "switched" {
		t.Fatalf("state current branch = %q", state.CurrentBranch)
	}
	var switched, createdOnly *app.Branch
	for i := range state.Branches {
		switch state.Branches[i].Name {
		case "switched":
			switched = &state.Branches[i]
		case "created-only":
			createdOnly = &state.Branches[i]
		}
	}
	if switched == nil || !switched.Current || createdOnly == nil || createdOnly.Current {
		t.Fatalf("branch state after create = %+v", state.Branches)
	}
}

func TestCreateBranchUsesBranchTagAndRemoteTrackingStartPoints(t *testing.T) {
	fixture := newRemoteFixture(t)
	root := fixture.root
	controller := fixture.controller
	git(t, root, "tag", "release-1")
	git(t, root, "branch", "base")
	base := branchCommit(t, root, "refs/heads/base")
	tagged := branchCommit(t, root, "refs/tags/release-1")
	remoteMain := branchCommit(t, root, "refs/remotes/origin/main")

	if err := controller.CreateBranch(context.Background(), "from-branch", app.BranchCreateOptions{StartPoint: "base"}); err != nil {
		t.Fatalf("create from branch: %v", err)
	}
	if got := currentBranch(t, root); got != "from-branch" {
		t.Fatalf("current after branch start point = %q", got)
	}
	if got := branchCommit(t, root, "refs/heads/from-branch"); got != base {
		t.Fatalf("from-branch ref = %s, want %s", got, base)
	}

	if err := controller.CreateBranch(context.Background(), "from-tag", app.BranchCreateOptions{StartPoint: "release-1"}); err != nil {
		t.Fatalf("create from tag: %v", err)
	}
	if got := currentBranch(t, root); got != "from-tag" {
		t.Fatalf("current after tag start point = %q", got)
	}
	if got := branchCommit(t, root, "refs/heads/from-tag"); got != tagged {
		t.Fatalf("from-tag ref = %s, want %s", got, tagged)
	}

	if err := controller.CreateBranch(context.Background(), "remote-copy", app.BranchCreateOptions{StartPoint: "origin/main", CreateOnly: true}); err != nil {
		t.Fatalf("create-only from remote-tracking ref: %v", err)
	}
	if got := currentBranch(t, root); got != "from-tag" {
		t.Fatalf("create-only from remote changed current branch to %q", got)
	}
	if got := branchCommit(t, root, "refs/heads/remote-copy"); got != remoteMain {
		t.Fatalf("remote-copy ref = %s, want %s", got, remoteMain)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "--abbrev-ref", "remote-copy@{upstream}")); got != "origin/main" {
		t.Fatalf("remote-copy upstream = %q, want origin/main", got)
	}

	if err := controller.CreateBranch(context.Background(), "remote-switch", app.BranchCreateOptions{StartPoint: "origin/main"}); err != nil {
		t.Fatalf("create-and-switch from remote-tracking ref: %v", err)
	}
	if got := currentBranch(t, root); got != "remote-switch" {
		t.Fatalf("current after remote start point = %q", got)
	}
	if got := branchCommit(t, root, "refs/heads/remote-switch"); got != remoteMain {
		t.Fatalf("remote-switch ref = %s, want %s", got, remoteMain)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "--abbrev-ref", "remote-switch@{upstream}")); got != "origin/main" {
		t.Fatalf("remote-switch upstream = %q, want origin/main", got)
	}
	state := controller.SourceControlState()
	for _, branch := range state.Branches {
		if branch.Name == "remote-switch" && branch.Upstream != "origin/main" {
			t.Fatalf("remote-switch state = %+v", branch)
		}
	}
}

func TestDeleteBranchRequiresForceForUnmergedAndKeepsCommitObject(t *testing.T) {
	root := newBranchTestRepo(t)
	main := currentBranch(t, root)
	git(t, root, "branch", "merged")
	git(t, root, "checkout", "-b", "unmerged")
	writeFile(t, root, "note.txt", "unique unmerged work\n")
	git(t, root, "commit", "-am", "unmerged work")
	unmergedCommit := branchCommit(t, root, "HEAD")
	git(t, root, "checkout", main)
	controller := openBranchTestController(t, root)

	mergedConfirmation, err := controller.RequestDeleteBranch(context.Background(), "merged")
	if err != nil {
		t.Fatalf("RequestDeleteBranch merged: %v", err)
	}
	if mergedConfirmation.Unmerged {
		t.Fatalf("merged confirmation reported unmerged: %+v", mergedConfirmation)
	}
	if err := controller.ConfirmDeleteBranch(context.Background(), mergedConfirmation, false); err != nil {
		t.Fatalf("delete merged branch: %v", err)
	}

	confirmation, err := controller.RequestDeleteBranch(context.Background(), "unmerged")
	if err != nil {
		t.Fatalf("RequestDeleteBranch unmerged: %v", err)
	}
	if !confirmation.Unmerged {
		t.Fatalf("unmerged confirmation = %+v", confirmation)
	}
	impact := strings.ToLower(confirmation.Impact)
	if !strings.Contains(impact, "not fully merged") || !strings.Contains(impact, "cancel") || !strings.Contains(impact, "force") {
		t.Fatalf("unmerged impact lacks warning: %q", confirmation.Impact)
	}
	if err := controller.ConfirmDeleteBranch(context.Background(), confirmation, false); err == nil || !strings.Contains(strings.ToLower(err.Error()), "force") {
		t.Fatalf("unforced unmerged deletion error = %v", err)
	}
	if got := branchCommit(t, root, "refs/heads/unmerged"); got != unmergedCommit {
		t.Fatalf("unforced deletion changed unmerged ref to %s", got)
	}

	confirmation, err = controller.RequestDeleteBranch(context.Background(), "unmerged")
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDeleteBranch(context.Background(), confirmation, true); err != nil {
		t.Fatalf("force delete unmerged branch: %v", err)
	}
	if output, err := runGit(root, "rev-parse", "--verify", "refs/heads/unmerged"); err == nil {
		t.Fatalf("force-deleted branch still exists: %s", output)
	}
	if _, err := runGit(root, "cat-file", "-e", unmergedCommit+"^{commit}"); err != nil {
		t.Fatalf("force deletion removed the commit object: %v", err)
	}

	confirmation, err = controller.RequestDeleteBranch(context.Background(), main)
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDeleteBranch(context.Background(), confirmation, true); err == nil {
		t.Fatal("force deleted the current branch")
	}
	git(t, root, "rev-parse", "--verify", "refs/heads/"+main)
}

func TestCreateBranchAndSwitchProtectUnsavedEditors(t *testing.T) {
	root := newBranchTestRepo(t)
	main := currentBranch(t, root)
	git(t, root, "checkout", "-b", "feature")
	writeFile(t, root, "note.txt", "feature\n")
	git(t, root, "commit", "-am", "feature")
	git(t, root, "checkout", main)
	controller := openBranchTestController(t, root)
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("precious unsaved draft\n"); err != nil {
		t.Fatal(err)
	}

	err := controller.CreateBranch(context.Background(), "would-switch", app.BranchCreateOptions{})
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "unsaved") {
		t.Fatalf("default CreateBranch with unsaved editor error = %v", err)
	}
	if output, err := runGit(root, "rev-parse", "--verify", "refs/heads/would-switch"); err == nil {
		t.Fatalf("rejected CreateBranch created a ref: %s", output)
	}
	if got := currentBranch(t, root); got != main {
		t.Fatalf("rejected CreateBranch changed current branch to %q", got)
	}
	if document := controller.SourceControlState().Document; document.Text != "precious unsaved draft\n" || !document.Dirty {
		t.Fatalf("rejected CreateBranch lost the draft: %+v", document)
	}

	if err := controller.CreateBranch(context.Background(), "safe-copy", app.BranchCreateOptions{CreateOnly: true}); err != nil {
		t.Fatalf("create-only should not touch the editor: %v", err)
	}
	if got := controller.SourceControlState().Document; got.Text != "precious unsaved draft\n" || !got.Dirty {
		t.Fatalf("create-only changed the editor: %+v", got)
	}
}

func TestBranchOperationsRejectInProgressMergeRebaseAndCherryPick(t *testing.T) {
	tests := []struct {
		name      string
		operation string
		setup     func(t *testing.T, root string)
	}{
		{name: "merge", operation: "merge", setup: func(t *testing.T, root string) {
			git(t, root, "checkout", "-b", "feature")
			writeFile(t, root, "note.txt", "feature\n")
			git(t, root, "commit", "-am", "feature")
			git(t, root, "checkout", "main")
			writeFile(t, root, "note.txt", "main\n")
			git(t, root, "commit", "-am", "main")
			if output, err := runGit(root, "merge", "feature"); err == nil {
				t.Fatalf("merge unexpectedly succeeded: %s", output)
			}
		}},
		{name: "rebase", operation: "rebase", setup: func(t *testing.T, root string) {
			git(t, root, "checkout", "-b", "feature")
			writeFile(t, root, "note.txt", "feature\n")
			git(t, root, "commit", "-am", "feature")
			git(t, root, "checkout", "main")
			writeFile(t, root, "note.txt", "main\n")
			git(t, root, "commit", "-am", "main")
			git(t, root, "checkout", "feature")
			if output, err := runGit(root, "rebase", "main"); err == nil {
				t.Fatalf("rebase unexpectedly succeeded: %s", output)
			}
		}},
		{name: "cherry-pick", operation: "cherry-pick", setup: func(t *testing.T, root string) {
			git(t, root, "checkout", "-b", "feature")
			writeFile(t, root, "note.txt", "feature\n")
			git(t, root, "commit", "-am", "feature")
			git(t, root, "checkout", "main")
			writeFile(t, root, "note.txt", "main\n")
			git(t, root, "commit", "-am", "main")
			if output, err := runGit(root, "cherry-pick", "feature"); err == nil {
				t.Fatalf("cherry-pick unexpectedly succeeded: %s", output)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := newBranchTestRepo(t)
			test.setup(t, root)
			before := git(t, root, "for-each-ref", "--format=%(refname:short)", "refs/heads")
			controller := openBranchTestController(t, root)

			checks := []struct {
				name string
				run  func() error
			}{
				{name: "create and switch", run: func() error {
					return controller.CreateBranch(context.Background(), "new-branch", app.BranchCreateOptions{})
				}},
				{name: "create only", run: func() error {
					return controller.CreateBranch(context.Background(), "new-branch", app.BranchCreateOptions{CreateOnly: true})
				}},
				{name: "switch", run: func() error {
					return controller.SwitchBranch(context.Background(), "feature")
				}},
				{name: "rename", run: func() error {
					return controller.RenameBranch(context.Background(), "feature", "renamed")
				}},
				{name: "delete request", run: func() error {
					_, err := controller.RequestDeleteBranch(context.Background(), "feature")
					return err
				}},
			}
			for _, check := range checks {
				if err := check.run(); err == nil || !strings.Contains(strings.ToLower(err.Error()), test.operation+" is in progress") {
					t.Fatalf("%s during %s error = %v", check.name, test.operation, err)
				}
			}
			if after := git(t, root, "for-each-ref", "--format=%(refname:short)", "refs/heads"); after != before {
				t.Fatalf("rejected operations changed refs:\nbefore=%s\nafter=%s", before, after)
			}
			for _, name := range []string{"new-branch", "renamed"} {
				if output, err := runGit(root, "rev-parse", "--verify", "refs/heads/"+name); err == nil {
					t.Fatalf("rejected operation created %s: %s", name, output)
				}
			}
		})
	}
}

func TestDeleteRemoteBranchRequiresConfirmationAndPreservesLocalBranch(t *testing.T) {
	fixture := newRemoteFixture(t)
	root := fixture.root
	controller := fixture.controller
	fixture.commit("remote feature\n", "remote feature")
	git(t, fixture.seed, "checkout", "-b", "feature")
	git(t, fixture.seed, "push", "origin", "feature")
	if err := controller.Fetch(context.Background(), "origin"); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	git(t, root, "branch", "--track", "feature", "origin/feature")
	remoteTip := branchCommit(t, root, "refs/remotes/origin/feature")
	localTip := branchCommit(t, root, "refs/heads/feature")

	state := controller.SourceControlState()
	found := false
	for _, branch := range state.RemoteBranches {
		if branch.Remote == "origin" && branch.Name == "feature" && branch.Ref == "refs/remotes/origin/feature" {
			found = true
		}
	}
	if !found {
		t.Fatalf("remote branch state = %+v", state.RemoteBranches)
	}

	confirmation, err := controller.RequestDeleteRemoteBranch(context.Background(), "origin", "feature")
	if err != nil {
		t.Fatalf("RequestDeleteRemoteBranch: %v", err)
	}
	impact := strings.ToLower(confirmation.Impact)
	if confirmation.Remote != "origin" || confirmation.Name != "feature" || !strings.Contains(impact, "remote") || !strings.Contains(impact, "collaborator") || !strings.Contains(impact, "local branch") {
		t.Fatalf("remote branch impact = %+v", confirmation)
	}
	controller.CancelDeleteRemoteBranch()
	if err := controller.ConfirmDeleteRemoteBranch(context.Background(), confirmation); err == nil {
		t.Fatal("cancelled remote branch deletion still ran")
	}
	if got := branchCommit(t, fixture.remote, "refs/heads/feature"); got != remoteTip {
		t.Fatalf("cancelled deletion changed remote ref to %s", got)
	}

	confirmation, err = controller.RequestDeleteRemoteBranch(context.Background(), "origin", "feature")
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDeleteRemoteBranch(context.Background(), confirmation); err != nil {
		t.Fatalf("ConfirmDeleteRemoteBranch: %v", err)
	}
	if output, err := runGit(fixture.remote, "rev-parse", "--verify", "refs/heads/feature"); err == nil {
		t.Fatalf("remote branch still exists: %s", output)
	}
	if got := branchCommit(t, root, "refs/heads/feature"); got != localTip {
		t.Fatalf("remote deletion changed local branch to %s, want %s", got, localTip)
	}
	if _, err := runGit(root, "cat-file", "-e", localTip+"^{commit}"); err != nil {
		t.Fatalf("remote deletion removed the local commit object: %v", err)
	}
	state = controller.SourceControlState()
	for _, branch := range state.RemoteBranches {
		if branch.Remote == "origin" && branch.Name == "feature" {
			t.Fatalf("deleted remote branch remains in state: %+v", state.RemoteBranches)
		}
	}

	if _, err := controller.RequestDeleteRemoteBranch(context.Background(), "", "feature"); err == nil {
		t.Fatal("blank remote was accepted")
	}
	if _, err := controller.RequestDeleteRemoteBranch(context.Background(), "origin", ""); err == nil {
		t.Fatal("blank remote branch was accepted")
	}
}
