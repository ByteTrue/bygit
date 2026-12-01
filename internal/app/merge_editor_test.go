package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
)

// conflictFixture builds a real divergent history, merges it, and leaves the
// controller looking at Git's unresolved index.
func conflictFixture(t *testing.T, files map[string][3]string) (*app.Controller, string) {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	git(t, root, "config", "merge.conflictStyle", "diff3")
	for path, versions := range files {
		writeFile(t, root, path, versions[0])
	}
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	git(t, root, "checkout", "-b", "feature")
	for path, versions := range files {
		writeFile(t, root, path, versions[2])
	}
	git(t, root, "commit", "-am", "incoming")
	git(t, root, "checkout", "main")
	for path, versions := range files {
		writeFile(t, root, path, versions[1])
	}
	git(t, root, "commit", "-am", "current")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.Merge(context.Background(), "feature", app.MergeOptions{}); err == nil {
		controller.Close()
		t.Fatal("Merge succeeded despite text conflicts")
	}
	return controller, root
}

func conflictChange(t *testing.T, controller *app.Controller, path string) app.Change {
	t.Helper()
	for _, change := range controller.State().Changes {
		if change.Path == path && change.Area == app.Conflicts {
			return change
		}
	}
	t.Fatalf("conflict change for %s not found: %+v", path, controller.State().Changes)
	return app.Change{}
}

func openConflictEditor(t *testing.T, controller *app.Controller, path string) app.MergeEditor {
	t.Helper()
	change := conflictChange(t, controller, path)
	if err := controller.OpenMergeEditor(context.Background(), change); err != nil {
		t.Fatalf("OpenMergeEditor: %v", err)
	}
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.MergeEditorLoading && s.MergeEditor != nil && s.MergeEditor.Path == path
	})
	return *state.MergeEditor
}

func hasConflictMarkers(text string) bool {
	for _, marker := range []string{"<<<<<<<", "|||||||", "=======", ">>>>>>>"} {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

func TestMergeEditorLoadsRealBaseCurrentAndIncomingStages(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"file.txt": {"header\nbase one\nmiddle\nbase two\nfooter\n", "header\ncurrent one\nmiddle\ncurrent two\nfooter\n", "header\nincoming one\nmiddle\nincoming two\nfooter\n"},
	})
	defer controller.Close()

	editor := openConflictEditor(t, controller, "file.txt")
	if editor.BaseText != "header\nbase one\nmiddle\nbase two\nfooter\n" {
		t.Fatalf("base stage = %q", editor.BaseText)
	}
	if editor.CurrentText != "header\ncurrent one\nmiddle\ncurrent two\nfooter\n" {
		t.Fatalf("current stage = %q", editor.CurrentText)
	}
	if editor.IncomingText != "header\nincoming one\nmiddle\nincoming two\nfooter\n" {
		t.Fatalf("incoming stage = %q", editor.IncomingText)
	}
	if len(editor.Conflicts) != 2 {
		t.Fatalf("conflicts = %d, want 2: %+v", len(editor.Conflicts), editor.Conflicts)
	}
	first := editor.Conflicts[0]
	if first.CurrentText != "current one\n" || first.BaseText != "base one\n" || first.IncomingText != "incoming one\n" || !first.HasBase {
		t.Fatalf("first conflict = %+v", first)
	}
	if first.StartLine < 1 || first.EndLine <= first.StartLine {
		t.Fatalf("first conflict display lines = %d-%d", first.StartLine, first.EndLine)
	}
	second := editor.Conflicts[1]
	if second.CurrentText != "current two\n" || second.BaseText != "base two\n" || second.IncomingText != "incoming two\n" {
		t.Fatalf("second conflict = %+v", second)
	}
	if editor.Unresolved != 2 || !editor.HasMarkers {
		t.Fatalf("editor conflict summary = unresolved %d markers %v", editor.Unresolved, editor.HasMarkers)
	}
	state := controller.State()
	if state.Document.Path != "file.txt" || state.Document.Dirty {
		t.Fatalf("result document = %+v, want clean active file", state.Document)
	}
	disk := string(mustReadFile(t, filepath.Join(root, "file.txt")))
	if state.Document.Text != disk || !hasConflictMarkers(disk) {
		t.Fatalf("result must be the real working file with markers; document=%q disk=%q", state.Document.Text, disk)
	}
}

func TestMergeEditorAcceptsCombinesEditsSavesAndDiscards(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"file.txt": {"header\nbase one\nmiddle\nbase two\nfooter\n", "header\ncurrent one\nmiddle\ncurrent two\nfooter\n", "header\nincoming one\nmiddle\nincoming two\nfooter\n"},
	})
	defer controller.Close()
	diskBefore := string(mustReadFile(t, filepath.Join(root, "file.txt")))
	openConflictEditor(t, controller, "file.txt")

	if err := controller.AcceptMergeRegion(0, app.MergeAcceptCurrent); err != nil {
		t.Fatalf("accept current: %v", err)
	}
	state := controller.State()
	if !strings.Contains(state.Document.Text, "current one\n") || strings.Contains(state.Document.Text, "incoming one\n") {
		t.Fatalf("accept current result = %q", state.Document.Text)
	}
	if state.MergeEditor == nil || state.MergeEditor.Unresolved != 1 {
		t.Fatalf("accept current left editor %+v", state.MergeEditor)
	}
	if !state.Document.Dirty {
		t.Fatal("accepting a region must make the result dirty")
	}
	if err := controller.DiscardMergeEditor(context.Background()); err != nil {
		t.Fatalf("DiscardMergeEditor: %v", err)
	}
	state = controller.State()
	if state.Document.Text != diskBefore || state.Document.Dirty {
		t.Fatalf("discard result = %+v, disk %q", state.Document, diskBefore)
	}
	if state.MergeEditor == nil || state.MergeEditor.Unresolved != 2 {
		t.Fatalf("discard did not rescan conflicts: %+v", state.MergeEditor)
	}

	if err := controller.AcceptMergeRegion(0, app.MergeAcceptIncoming); err != nil {
		t.Fatalf("accept incoming: %v", err)
	}
	if err := controller.AcceptMergeRegion(0, app.MergeAcceptBoth); err != nil {
		t.Fatalf("accept both: %v", err)
	}
	state = controller.State()
	want := "header\nincoming one\nmiddle\ncurrent two\nincoming two\nfooter\n"
	if state.Document.Text != want {
		t.Fatalf("combined result = %q, want %q", state.Document.Text, want)
	}
	if state.MergeEditor.Unresolved != 0 || state.MergeEditor.HasMarkers {
		t.Fatalf("combined conflict summary = %+v", state.MergeEditor)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "file.txt"))); got != diskBefore {
		t.Fatalf("unsaved accepts wrote disk: %q", got)
	}

	if err := controller.EditMergeResult(state.Document.Text + "manual edit\n"); err != nil {
		t.Fatalf("EditMergeResult: %v", err)
	}
	if err := controller.SaveMergeEditor(context.Background()); err != nil {
		t.Fatalf("SaveMergeEditor: %v", err)
	}
	state = controller.State()
	if state.Document.Dirty {
		t.Fatalf("saved result still dirty: %+v", state.Document)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "file.txt"))); !strings.HasSuffix(got, "manual edit\n") {
		t.Fatalf("saved disk result = %q", got)
	}
	if unmerged := git(t, root, "ls-files", "-u", "--", "file.txt"); unmerged == "" {
		t.Fatal("SaveMergeEditor must not mark the Git conflict resolved")
	}
	if state.MergeEditor == nil || state.MergeEditor.Path != "file.txt" {
		t.Fatalf("save closed the Merge Editor: %+v", state.MergeEditor)
	}
}

func TestMergeEditorCompleteStagesOneFileAndContinuesOnlyAfterAllResolved(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"a.txt": {"base a\n", "current a\n", "incoming a\n"},
		"b.txt": {"base b\n", "current b\n", "incoming b\n"},
	})
	defer controller.Close()
	openConflictEditor(t, controller, "a.txt")
	if err := controller.EditMergeResult("resolved a\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CompleteMergeEditor(context.Background()); err != nil {
		t.Fatalf("CompleteMergeEditor a: %v", err)
	}
	state := controller.State()
	if state.MergeEditor != nil || state.MergeEditorLoading {
		t.Fatalf("complete left editor open: %+v", state.MergeEditor)
	}
	if !state.Merge.InProgress || state.Merge.AwaitingCommit {
		t.Fatalf("completing one of two files ended or finished the merge: %+v", state.Merge)
	}
	if got := git(t, root, "ls-files", "-u", "--", "a.txt"); got != "" {
		t.Fatalf("a.txt still unmerged: %q", got)
	}
	if got := git(t, root, "ls-files", "-u", "--", "b.txt"); got == "" {
		t.Fatal("b.txt was staged without being resolved")
	}
	if state.Notification == nil || state.Notification.Summary != "Conflict resolved" || !strings.Contains(state.Notification.Detail, "1 conflicted") {
		t.Fatalf("partial completion notification = %+v", state.Notification)
	}
	if err := continueMerge(controller); err == nil {
		t.Fatal("ContinueMerge succeeded with b.txt still unmerged")
	} else if !strings.Contains(err.Error(), "resolve and stage conflicted files first") || !strings.Contains(err.Error(), "b.txt") {
		t.Fatalf("ContinueMerge error = %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "--git-path", "MERGE_HEAD")); got == "" {
		t.Fatal("MERGE_HEAD path missing")
	}

	openConflictEditor(t, controller, "b.txt")
	if err := controller.EditMergeResult("resolved b\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CompleteMergeEditor(context.Background()); err != nil {
		t.Fatalf("CompleteMergeEditor b: %v", err)
	}
	state = controller.State()
	if !state.Merge.InProgress || !state.Merge.AwaitingCommit || state.MergeEditor != nil {
		t.Fatalf("last conflict did not await an explicit commit: merge %+v editor %+v", state.Merge, state.MergeEditor)
	}
	if state.Notification == nil || state.Notification.Summary != "All conflicts resolved" || !strings.Contains(state.Notification.Detail, "Continue Merge") {
		t.Fatalf("resolved notification = %+v", state.Notification)
	}
	headBefore := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	if got := git(t, root, "show", "HEAD:a.txt"); got != "current a\n" {
		t.Fatalf("HEAD changed before the explicit finish: %q", got)
	}
	if got := strings.TrimSpace(git(t, root, "status", "--porcelain")); !strings.Contains(got, "a.txt") || !strings.Contains(got, "b.txt") {
		t.Fatalf("resolutions are not staged for the explicit commit: %q", got)
	}
	if err := continueMerge(controller); err != nil {
		t.Fatalf("ContinueMerge after all conflicts resolved: %v", err)
	}
	state = controller.State()
	if state.Merge.InProgress || state.MergeEditor != nil {
		t.Fatalf("merge not finished: merge %+v editor %+v notification %+v status %q log %q", state.Merge, state.MergeEditor, state.Notification, git(t, root, "status", "--porcelain"), git(t, root, "log", "--oneline", "-3"))
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got == headBefore {
		t.Fatal("ContinueMerge did not create the merge commit")
	}
	if got := git(t, root, "show", "HEAD:a.txt"); got != "resolved a\n" {
		t.Fatalf("merged a.txt = %q", got)
	}
	if got := git(t, root, "show", "HEAD:b.txt"); got != "resolved b\n" {
		t.Fatalf("merged b.txt = %q", got)
	}
	if parents := strings.Fields(git(t, root, "show", "-s", "--format=%P", "HEAD")); len(parents) != 2 {
		t.Fatalf("merge parents = %v, want two", parents)
	}
	if got := strings.TrimSpace(git(t, root, "status", "--porcelain")); got != "" {
		t.Fatalf("working tree after complete = %q, want clean", got)
	}
	if state.Notification == nil || state.Notification.Summary != "Merge completed" {
		t.Fatalf("completion notification = %+v", state.Notification)
	}
}

func TestContinueMergeRequiresSingleUseFinishConfirmation(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"a.txt": {"base a\n", "current a\n", "incoming a\n"},
	})
	defer controller.Close()
	openConflictEditor(t, controller, "a.txt")
	if err := controller.EditMergeResult("resolved a\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CompleteMergeEditor(context.Background()); err != nil {
		t.Fatal(err)
	}
	state := controller.State()
	if !state.Merge.InProgress || !state.Merge.AwaitingCommit {
		t.Fatalf("resolved merge state = %+v", state.Merge)
	}
	headBefore := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	if err := controller.ContinueMerge(context.Background(), app.MergeFinishConfirmation{}); err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("unconfirmed ContinueMerge error = %v", err)
	}
	if state := controller.State(); !state.Merge.InProgress || !state.Merge.AwaitingCommit {
		t.Fatalf("unconfirmed ContinueMerge changed merge = %+v", state.Merge)
	}
	confirmation, err := controller.RequestContinueMerge()
	if err != nil {
		t.Fatal(err)
	}
	if confirmation.Head != state.Merge.Head || !strings.Contains(confirmation.Impact, "merge commit") {
		t.Fatalf("confirmation = %+v", confirmation)
	}
	controller.CancelContinueMerge()
	if err := controller.ContinueMerge(context.Background(), confirmation); err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("canceled confirmation error = %v", err)
	}
	if state := controller.State(); !state.Merge.InProgress || !state.Merge.AwaitingCommit {
		t.Fatalf("canceled confirmation changed merge = %+v", state.Merge)
	}
	confirmation, err = controller.RequestContinueMerge()
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ContinueMerge(context.Background(), confirmation); err != nil {
		t.Fatal(err)
	}
	state = controller.State()
	if state.Merge.InProgress {
		t.Fatalf("merge still in progress: %+v", state.Merge)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got == headBefore {
		t.Fatal("ContinueMerge did not create the merge commit")
	}
	if err := controller.ContinueMerge(context.Background(), confirmation); err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("reused confirmation error = %v", err)
	}
	if _, err := controller.RequestContinueMerge(); err == nil || !strings.Contains(err.Error(), "no merge") {
		t.Fatalf("RequestContinueMerge after finish error = %v", err)
	}
}

func TestContinueMergeConfirmationRejectsAbortedMerge(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"a.txt": {"base a\n", "current a\n", "incoming a\n"},
	})
	defer controller.Close()
	openConflictEditor(t, controller, "a.txt")
	if err := controller.EditMergeResult("resolved a\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CompleteMergeEditor(context.Background()); err != nil {
		t.Fatal(err)
	}
	headBefore := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	confirmation, err := controller.RequestContinueMerge()
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.AbortMerge(context.Background()); err != nil {
		t.Fatal(err)
	}
	if state := controller.State(); state.Merge.InProgress {
		t.Fatalf("abort left merge in progress: %+v", state.Merge)
	}
	if err := controller.ContinueMerge(context.Background(), confirmation); err == nil || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("confirmation after abort error = %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != headBefore {
		t.Fatalf("rejected confirmation changed HEAD: %q want %q", got, headBefore)
	}
	if got := git(t, root, "show", "HEAD:a.txt"); got != "current a\n" {
		t.Fatalf("aborted merge blob = %q", got)
	}
}

func TestMergeEditorRefusesUnresolvedCompletionAndProtectsUnsavedResult(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"a.txt": {"base a\n", "current a\n", "incoming a\n"},
		"b.txt": {"base b\n", "current b\n", "incoming b\n"},
	})
	defer controller.Close()
	openConflictEditor(t, controller, "a.txt")
	diskBefore := string(mustReadFile(t, filepath.Join(root, "a.txt")))

	if err := controller.CompleteMergeEditor(context.Background()); err == nil {
		t.Fatal("CompleteMergeEditor accepted unresolved markers")
	} else if !strings.Contains(err.Error(), "remaining conflict markers") {
		t.Fatalf("CompleteMergeEditor error = %v", err)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "a.txt"))); got != diskBefore {
		t.Fatalf("refused completion wrote disk: %q", got)
	}
	if got := git(t, root, "ls-files", "-u", "--", "a.txt"); got == "" {
		t.Fatal("refused completion staged the conflict")
	}
	if !controller.State().Merge.InProgress {
		t.Fatal("refused completion ended the merge")
	}

	if err := controller.EditMergeResult("resolved\n>>>>>>> stray marker\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CompleteMergeEditor(context.Background()); err == nil {
		t.Fatal("CompleteMergeEditor accepted a stray end marker")
	}
	if err := controller.CancelMergeEditor(); err == nil {
		t.Fatal("CancelMergeEditor discarded an unsaved result")
	}
	if got := controller.State().MergeEditor; got == nil || got.Path != "a.txt" {
		t.Fatalf("cancel removed dirty editor: %+v", got)
	}

	other := conflictChange(t, controller, "b.txt")
	controller.SelectChange(other)
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Notification != nil
	})
	if state.Notification.Summary != "Merge Editor has unsaved changes" {
		t.Fatalf("selection notification = %+v", state.Notification)
	}
	if state.MergeEditor == nil || state.MergeEditor.Path != "a.txt" {
		t.Fatalf("selection replaced dirty editor: %+v", state.MergeEditor)
	}
	if err := controller.OpenMergeEditor(context.Background(), other); err == nil {
		t.Fatal("OpenMergeEditor replaced a dirty editor")
	}

	if err := controller.SaveMergeEditor(context.Background()); err != nil {
		t.Fatalf("SaveMergeEditor with stray marker: %v", err)
	}
	if err := controller.StageChange(context.Background(), conflictChange(t, controller, "a.txt")); err == nil {
		t.Fatal("StageChange marked a file with a stray marker resolved")
	} else if !strings.Contains(err.Error(), "resolve conflict markers") {
		t.Fatalf("StageChange error = %v", err)
	}
	if err := controller.CancelMergeEditor(); err != nil {
		t.Fatalf("CancelMergeEditor after save: %v", err)
	}
	if controller.State().MergeEditor != nil {
		t.Fatal("CancelMergeEditor did not close the saved editor")
	}
	if err := continueMerge(controller); err == nil {
		t.Fatal("ContinueMerge succeeded with both files unmerged")
	}
}

func TestMergeEditorCompleteRefusesOtherUnsavedDocuments(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"a.txt": {"base a\n", "current a\n", "incoming a\n"},
	})
	defer controller.Close()
	writeFile(t, root, "notes.txt", "original notes\n")
	if err := controller.OpenDocument(context.Background(), "notes.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("edited notes\n"); err != nil {
		t.Fatal(err)
	}
	openConflictEditor(t, controller, "a.txt")
	if err := controller.EditMergeResult("resolved a\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CompleteMergeEditor(context.Background()); err == nil {
		t.Fatal("CompleteMergeEditor ignored another unsaved document")
	} else if !strings.Contains(err.Error(), "other unsaved changes") {
		t.Fatalf("CompleteMergeEditor error = %v", err)
	}
	if got := git(t, root, "ls-files", "-u", "--", "a.txt"); got == "" {
		t.Fatal("refused completion staged a.txt")
	}
	if err := controller.OpenDocument(context.Background(), "notes.txt"); err != nil {
		t.Fatalf("OpenDocument notes: %v", err)
	}
	if err := controller.SaveDocument(context.Background()); err != nil {
		t.Fatalf("SaveDocument notes: %v", err)
	}
	if err := controller.OpenMergeEditor(context.Background(), conflictChange(t, controller, "a.txt")); err != nil {
		t.Fatalf("reopen Merge Editor: %v", err)
	}
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.MergeEditorLoading && s.MergeEditor != nil && s.MergeEditor.Path == "a.txt"
	})
	if err := controller.CompleteMergeEditor(context.Background()); err != nil {
		t.Fatalf("CompleteMergeEditor after saving other document: %v", err)
	}
}

func TestStageChangeRefusesUnresolvedConflictMarkers(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"file.txt": {"base\n", "current\n", "incoming\n"},
	})
	defer controller.Close()
	change := conflictChange(t, controller, "file.txt")
	if err := controller.StageChange(context.Background(), change); err == nil {
		t.Fatal("StageChange marked marker text resolved")
	} else if !strings.Contains(err.Error(), "resolve conflict markers") {
		t.Fatalf("StageChange error = %v", err)
	}
	if got := git(t, root, "ls-files", "-u", "--", "file.txt"); got == "" {
		t.Fatal("StageChange staged an unresolved conflict")
	}
	if _, err := os.Stat(filepath.Join(root, "file.txt")); err != nil {
		t.Fatalf("working file disappeared: %v", err)
	}
}

// modifyDeleteFixture builds a real modify/delete conflict. currentDeleted
// controls whether main (ours/current) or feature (theirs/incoming) removed
// the file; the other branch modified it.
func modifyDeleteFixture(t *testing.T, currentDeleted bool) (*app.Controller, string) {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "file.txt", "base\n")
	git(t, root, "add", "file.txt")
	git(t, root, "commit", "-m", "base")
	main := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "feature")
	if currentDeleted {
		writeFile(t, root, "file.txt", "incoming\n")
		git(t, root, "commit", "-am", "modify incoming")
	} else {
		git(t, root, "rm", "file.txt")
		git(t, root, "commit", "-m", "delete incoming")
	}
	git(t, root, "checkout", main)
	if currentDeleted {
		git(t, root, "rm", "file.txt")
		git(t, root, "commit", "-m", "delete current")
	} else {
		writeFile(t, root, "file.txt", "current\n")
		git(t, root, "commit", "-am", "modify current")
	}
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.Merge(context.Background(), "feature", app.MergeOptions{}); err == nil {
		controller.Close()
		t.Fatal("Merge succeeded despite a modify/delete conflict")
	}
	return controller, root
}

func TestMergeEditorDetectsDeletedSidesInBothDirections(t *testing.T) {
	for _, currentDeleted := range []bool{true, false} {
		name := "incoming-deleted"
		if currentDeleted {
			name = "current-deleted"
		}
		t.Run(name, func(t *testing.T) {
			controller, root := modifyDeleteFixture(t, currentDeleted)
			defer controller.Close()
			editor := openConflictEditor(t, controller, "file.txt")
			if editor.CurrentDeleted != currentDeleted {
				t.Fatalf("CurrentDeleted = %v, want %v", editor.CurrentDeleted, currentDeleted)
			}
			if editor.IncomingDeleted != !currentDeleted {
				t.Fatalf("IncomingDeleted = %v, want %v", editor.IncomingDeleted, !currentDeleted)
			}
			if editor.BaseText != "base\n" || editor.BaseMissing {
				t.Fatalf("base stage = %q missing=%v", editor.BaseText, editor.BaseMissing)
			}
			if len(editor.Conflicts) != 0 || editor.Unresolved != 0 || editor.HasMarkers {
				t.Fatalf("modify/delete conflict summary = %+v", editor)
			}
			deletedText := editor.CurrentText
			survivingText := editor.IncomingText
			if !currentDeleted {
				deletedText = editor.IncomingText
				survivingText = editor.CurrentText
			}
			if deletedText != "" {
				t.Fatalf("deleted side text = %q, want empty only on absent stage", deletedText)
			}
			deletedSide := app.MergeAcceptCurrent
			if !currentDeleted {
				deletedSide = app.MergeAcceptIncoming
			}
			if err := controller.AcceptMergeFile(deletedSide); err == nil {
				t.Fatal("AcceptMergeFile accepted a deleted side")
			}
			want := "incoming\n"
			if !currentDeleted {
				want = "current\n"
			}
			if survivingText != want {
				t.Fatalf("surviving stage = %q, want %q", survivingText, want)
			}
			state := controller.State()
			if state.Document.Text != want {
				t.Fatalf("initial result = %q, want surviving content %q", state.Document.Text, want)
			}
			if disk := string(mustReadFile(t, filepath.Join(root, "file.txt"))); disk != want {
				t.Fatalf("working result on disk = %q, want %q", disk, want)
			}
			survivingSide := app.MergeAcceptCurrent
			if currentDeleted {
				survivingSide = app.MergeAcceptIncoming
			}
			if err := controller.AcceptMergeFile(survivingSide); err != nil {
				t.Fatalf("AcceptMergeFile surviving side: %v", err)
			}
		})
	}
}

func TestMergeEditorExplicitCommitFinishesResolvedMerge(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"file.txt": {"base\n", "current\n", "incoming\n"},
	})
	defer controller.Close()
	openConflictEditor(t, controller, "file.txt")
	if err := controller.AcceptMergeFile(app.MergeAcceptCurrent); err != nil {
		t.Fatalf("AcceptMergeFile: %v", err)
	}
	if err := controller.CompleteMergeEditor(context.Background()); err != nil {
		t.Fatalf("CompleteMergeEditor: %v", err)
	}
	state := controller.State()
	if !state.Merge.InProgress || !state.Merge.AwaitingCommit {
		t.Fatalf("resolved merge did not await an explicit commit: %+v", state.Merge)
	}
	headBefore := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	if err := controller.Commit(context.Background(), app.CommitOptions{Message: "finish merge from the commit form"}); err != nil {
		t.Fatalf("Commit after conflict resolution: %v", err)
	}
	state = controller.State()
	if state.Merge.InProgress || state.MergeEditor != nil {
		t.Fatalf("explicit commit left merge/editor: %+v %+v", state.Merge, state.MergeEditor)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got == headBefore {
		t.Fatal("Commit did not create the merge commit")
	}
	if got := git(t, root, "show", "HEAD:file.txt"); got != "current\n" {
		t.Fatalf("committed resolution = %q", got)
	}
	if parents := strings.Fields(git(t, root, "show", "-s", "--format=%P", "HEAD")); len(parents) != 2 {
		t.Fatalf("merge parents = %v, want two", parents)
	}
	if got := strings.TrimSpace(git(t, root, "status", "--porcelain")); got != "" {
		t.Fatalf("working tree after explicit commit = %q", got)
	}
}

func TestMergeEditorAbortAfterAllConflictsResolvedHonorsUnsavedDocuments(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"file.txt": {"base\n", "current\n", "incoming\n"},
	})
	defer controller.Close()
	openConflictEditor(t, controller, "file.txt")
	if err := controller.AcceptMergeFile(app.MergeAcceptCurrent); err != nil {
		t.Fatalf("AcceptMergeFile: %v", err)
	}
	if err := controller.CompleteMergeEditor(context.Background()); err != nil {
		t.Fatalf("CompleteMergeEditor: %v", err)
	}
	state := controller.State()
	if !state.Merge.InProgress || !state.Merge.AwaitingCommit {
		t.Fatalf("resolved merge did not await an explicit finish: %+v", state.Merge)
	}
	headBefore := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	writeFile(t, root, "notes.txt", "notes\n")
	if err := controller.OpenDocument(context.Background(), "notes.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved notes\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.AbortMerge(context.Background()); err == nil || !strings.Contains(err.Error(), "unsaved") {
		t.Fatalf("AbortMerge at AwaitingCommit ignored an unsaved document: %v", err)
	}
	if state := controller.State(); !state.Merge.InProgress || !state.Merge.AwaitingCommit {
		t.Fatalf("refused abort changed the merge state: %+v", state.Merge)
	}
	if err := controller.SaveDocument(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := controller.AbortMerge(context.Background()); err != nil {
		t.Fatalf("AbortMerge after saving the draft: %v", err)
	}
	state = controller.State()
	if state.Merge.InProgress {
		t.Fatalf("AbortMerge left the merge running: %+v", state.Merge)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != headBefore {
		t.Fatal("AbortMerge moved HEAD instead of restoring it")
	}
	if got := git(t, root, "show", "HEAD:file.txt"); got != "current\n" {
		t.Fatalf("HEAD after abort = %q", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "file.txt"))); got != "current\n" {
		t.Fatalf("worktree after abort = %q", got)
	}
}

func TestMergeEditorResolvesModifyDeleteAsDeletionInBothDirections(t *testing.T) {
	for _, currentDeleted := range []bool{true, false} {
		name := "incoming-deleted"
		side := app.MergeAcceptIncoming
		if currentDeleted {
			name = "current-deleted"
			side = app.MergeAcceptCurrent
		}
		t.Run(name, func(t *testing.T) {
			controller, root := modifyDeleteFixture(t, currentDeleted)
			defer controller.Close()
			openConflictEditor(t, controller, "file.txt")
			if err := controller.ResolveMergeDeletion(context.Background(), side); err != nil {
				t.Fatalf("ResolveMergeDeletion: %v", err)
			}
			state := controller.State()
			if !state.Merge.InProgress || !state.Merge.AwaitingCommit {
				t.Fatalf("deletion did not await the explicit merge commit: %+v", state.Merge)
			}
			if state.MergeEditor != nil || state.MergeEditorLoading {
				t.Fatalf("deletion left the editor open: %+v", state.MergeEditor)
			}
			if state.Notification == nil || state.Notification.Summary != "All conflicts resolved" {
				t.Fatalf("deletion notification = %+v", state.Notification)
			}
			headBefore := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
			if _, err := os.Stat(filepath.Join(root, ".git", "MERGE_HEAD")); err != nil {
				t.Fatalf("merge ended before the explicit commit: %v", err)
			}
			if err := continueMerge(controller); err != nil {
				t.Fatalf("ContinueMerge after deletion resolution: %v", err)
			}
			state = controller.State()
			if state.Merge.InProgress || state.MergeEditor != nil {
				t.Fatalf("explicit merge finish left merge/editor: %+v %+v", state.Merge, state.MergeEditor)
			}
			if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got == headBefore {
				t.Fatal("ContinueMerge did not create the merge commit")
			}
			if _, err := os.Stat(filepath.Join(root, "file.txt")); !os.IsNotExist(err) {
				t.Fatalf("deleted file still exists: %v", err)
			}
			if got := strings.TrimSpace(git(t, root, "ls-files", "--", "file.txt")); got != "" {
				t.Fatalf("deleted path remains in the index: %q", got)
			}
			if got := strings.TrimSpace(git(t, root, "ls-files", "-u", "--", "file.txt")); got != "" {
				t.Fatalf("deleted path remains unmerged: %q", got)
			}
			if out, err := runGit(root, "cat-file", "-e", "HEAD:file.txt"); err == nil {
				t.Fatalf("merge commit still contains the deleted file: %s", out)
			}
			if parents := strings.Fields(git(t, root, "show", "-s", "--format=%P", "HEAD")); len(parents) != 2 {
				t.Fatalf("merge parents = %v, want two", parents)
			}
			if got := strings.TrimSpace(git(t, root, "status", "--porcelain")); got != "" {
				t.Fatalf("working tree after deletion = %q, want clean", got)
			}
			if state.Notification == nil || state.Notification.Summary != "Merge completed" {
				t.Fatalf("merge completion notification = %+v", state.Notification)
			}
		})
	}
}

func TestMergeEditorResolvesModifyDeleteKeepingSurvivingSide(t *testing.T) {
	for _, currentDeleted := range []bool{true, false} {
		name := "keep-current"
		survivingSide := app.MergeAcceptCurrent
		want := "current\n"
		if currentDeleted {
			name = "keep-incoming"
			survivingSide = app.MergeAcceptIncoming
			want = "incoming\n"
		}
		t.Run(name, func(t *testing.T) {
			controller, root := modifyDeleteFixture(t, currentDeleted)
			defer controller.Close()
			openConflictEditor(t, controller, "file.txt")
			if err := controller.AcceptMergeFile(survivingSide); err != nil {
				t.Fatalf("AcceptMergeFile: %v", err)
			}
			if err := controller.CompleteMergeEditor(context.Background()); err != nil {
				t.Fatalf("CompleteMergeEditor: %v", err)
			}
			state := controller.State()
			if !state.Merge.InProgress || !state.Merge.AwaitingCommit || state.MergeEditor != nil {
				t.Fatalf("surviving-side completion did not await the explicit merge commit: %+v %+v", state.Merge, state.MergeEditor)
			}
			headBefore := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
			if err := continueMerge(controller); err != nil {
				t.Fatalf("ContinueMerge after surviving-side completion: %v", err)
			}
			state = controller.State()
			if state.Merge.InProgress {
				t.Fatalf("explicit merge finish left the merge running: %+v", state.Merge)
			}
			if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got == headBefore {
				t.Fatal("ContinueMerge did not create the merge commit")
			}
			if got := string(mustReadFile(t, filepath.Join(root, "file.txt"))); got != want {
				t.Fatalf("surviving file = %q, want %q", got, want)
			}
			if got := strings.TrimSpace(git(t, root, "ls-files", "-u", "--", "file.txt")); got != "" {
				t.Fatalf("surviving path remains unmerged: %q", got)
			}
			if got := git(t, root, "show", "HEAD:file.txt"); got != want {
				t.Fatalf("merged blob = %q, want %q", got, want)
			}
			if got := strings.TrimSpace(git(t, root, "status", "--porcelain")); got != "" {
				t.Fatalf("working tree after surviving-side completion = %q", got)
			}
		})
	}
}

func TestMergeEditorRefusesEmptyOrUnsafeDeletionResolution(t *testing.T) {
	controller, root := modifyDeleteFixture(t, true)
	defer controller.Close()
	openConflictEditor(t, controller, "file.txt")
	before := string(mustReadFile(t, filepath.Join(root, "file.txt")))

	if err := controller.ResolveMergeDeletion(context.Background(), app.MergeAcceptIncoming); err == nil {
		t.Fatal("ResolveMergeDeletion accepted the surviving side as a deletion")
	}
	if err := controller.EditMergeResult(""); err != nil {
		t.Fatal(err)
	}
	if err := controller.CompleteMergeEditor(context.Background()); err == nil {
		t.Fatal("CompleteMergeEditor wrote an empty file for a deleted side")
	} else if !strings.Contains(err.Error(), "deleted") || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("empty completion error = %v", err)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "file.txt"))); got != before {
		t.Fatalf("refused empty completion changed disk: %q", got)
	}
	if got := strings.TrimSpace(git(t, root, "ls-files", "-u", "--", "file.txt")); got == "" {
		t.Fatal("refused empty completion marked the conflict resolved")
	}
	if err := controller.ResolveMergeDeletion(context.Background(), app.MergeAcceptCurrent); err == nil {
		t.Fatal("ResolveMergeDeletion discarded an unsaved result")
	}
	if !controller.State().Merge.InProgress || controller.State().MergeEditor == nil {
		t.Fatalf("refused deletion changed state: merge=%+v editor=%+v", controller.State().Merge, controller.State().MergeEditor)
	}

	if err := controller.DiscardMergeEditor(context.Background()); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "notes.txt", "notes\n")
	if err := controller.OpenDocument(context.Background(), "notes.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved notes\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.ResolveMergeDeletion(context.Background(), app.MergeAcceptCurrent); err == nil {
		t.Fatal("ResolveMergeDeletion ignored another unsaved document")
	} else if !strings.Contains(err.Error(), "other unsaved changes") {
		t.Fatalf("other unsaved error = %v", err)
	}

	normal, _ := conflictFixture(t, map[string][3]string{
		"file.txt": {"base\n", "current\n", "incoming\n"},
	})
	defer normal.Close()
	openConflictEditor(t, normal, "file.txt")
	if err := normal.ResolveMergeDeletion(context.Background(), app.MergeAcceptCurrent); err == nil {
		t.Fatal("ResolveMergeDeletion accepted a non-delete conflict")
	}
}

func TestMergeEditorDirtyResultRefusesAbortAndSavedResultAbortsCleanly(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"a.txt": {"base a\n", "current a\n", "incoming a\n"},
	})
	defer controller.Close()
	openConflictEditor(t, controller, "a.txt")
	mergeHead := strings.TrimSpace(git(t, root, "rev-parse", "--git-path", "MERGE_HEAD"))
	if !filepath.IsAbs(mergeHead) {
		mergeHead = filepath.Join(root, mergeHead)
	}
	if _, err := os.Stat(mergeHead); err != nil {
		t.Fatalf("MERGE_HEAD before abort: %v", err)
	}
	if err := controller.EditMergeResult("unsaved result\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.AbortMerge(context.Background()); err == nil {
		t.Fatal("AbortMerge discarded an unsaved Merge Editor result")
	} else if !strings.Contains(err.Error(), "save or discard unsaved changes") {
		t.Fatalf("AbortMerge error = %v", err)
	}
	if _, err := os.Stat(mergeHead); err != nil {
		t.Fatalf("refused abort removed MERGE_HEAD: %v", err)
	}
	if got := controller.State().MergeEditor; got == nil || got.Path != "a.txt" {
		t.Fatalf("refused abort removed editor: %+v", got)
	}

	if err := controller.SaveMergeEditor(context.Background()); err != nil {
		t.Fatalf("SaveMergeEditor: %v", err)
	}
	if err := controller.AbortMerge(context.Background()); err != nil {
		t.Fatalf("AbortMerge: %v", err)
	}
	state := controller.State()
	if state.Merge.InProgress || state.MergeEditor != nil || state.MergeEditorLoading {
		t.Fatalf("abort left merge/editor state: merge %+v editor %+v loading %v", state.Merge, state.MergeEditor, state.MergeEditorLoading)
	}
	if got := git(t, root, "ls-files", "-u"); got != "" {
		t.Fatalf("abort left unmerged index entries: %q", got)
	}
	if _, err := os.Stat(mergeHead); !os.IsNotExist(err) {
		t.Fatalf("abort left MERGE_HEAD: %v", err)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "a.txt"))); got != "current a\n" {
		t.Fatalf("working file after abort = %q", got)
	}
	if got := strings.TrimSpace(git(t, root, "status", "--porcelain")); got != "" {
		t.Fatalf("status after abort = %q", got)
	}
	if state.Notification == nil || state.Notification.Summary != "Merge aborted" {
		t.Fatalf("abort notification = %+v", state.Notification)
	}
}

func TestContinueMergeSurfacesPreCommitHookFailureAndKeepsHistory(t *testing.T) {
	controller, root := conflictFixture(t, map[string][3]string{
		"a.txt": {"base a\n", "current a\n", "incoming a\n"},
	})
	defer controller.Close()
	openConflictEditor(t, controller, "a.txt")
	if err := controller.EditMergeResult("resolved a\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.CompleteMergeEditor(context.Background()); err != nil {
		t.Fatal(err)
	}
	headBefore := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
	mergeHead := strings.TrimSpace(git(t, root, "rev-parse", "--git-path", "MERGE_HEAD"))
	if !filepath.IsAbs(mergeHead) {
		mergeHead = filepath.Join(root, mergeHead)
	}
	hook := strings.TrimSpace(git(t, root, "rev-parse", "--git-path", "hooks/pre-commit"))
	if !filepath.IsAbs(hook) {
		hook = filepath.Join(root, hook)
	}
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho 'pre-commit hook rejected merge finish' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	confirmation, err := controller.RequestContinueMerge()
	if err != nil {
		t.Fatal(err)
	}
	err = controller.ContinueMerge(context.Background(), confirmation)
	if err == nil || !strings.Contains(err.Error(), "pre-commit hook rejected merge finish") {
		t.Fatalf("ContinueMerge with failing hook = %v", err)
	}
	state := controller.State()
	if !state.Merge.InProgress || !state.Merge.AwaitingCommit {
		t.Fatalf("failed hook lost the explicit finish state: %+v", state.Merge)
	}
	if _, statErr := os.Stat(mergeHead); statErr != nil {
		t.Fatalf("failed hook removed MERGE_HEAD: %v", statErr)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD")); got != headBefore {
		t.Fatalf("failed hook moved HEAD: %q want %q", got, headBefore)
	}
	if state.Notification == nil || state.Notification.Summary != "Could not continue merge" || state.Notification.Success {
		t.Fatalf("failed hook notification = %+v", state.Notification)
	}
	if !strings.Contains(state.Notification.Detail, "pre-commit hook rejected merge finish") {
		t.Fatalf("failed hook detail = %q", state.Notification.Detail)
	}

	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	confirmation, err = controller.RequestContinueMerge()
	if err != nil {
		t.Fatalf("RequestContinueMerge after hook failure: %v", err)
	}
	if err := controller.ContinueMerge(context.Background(), confirmation); err != nil {
		t.Fatalf("ContinueMerge after hook removal: %v", err)
	}
	if got := strings.TrimSpace(git(t, root, "rev-parse", "HEAD^1")); got != headBefore {
		t.Fatalf("merge finish rewrote the first parent: %q want %q", got, headBefore)
	}
	if parents := strings.Fields(git(t, root, "rev-list", "--parents", "-n", "1", "HEAD")); len(parents) != 3 {
		t.Fatalf("merge finish parents = %v", parents)
	}
	if got := strings.TrimSpace(git(t, root, "status", "--porcelain")); got != "" {
		t.Fatalf("status after merge finish = %q", got)
	}
}
