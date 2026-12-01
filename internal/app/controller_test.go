package app_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"bygit/internal/app"
)

func TestOpenProjectShowsExplorerAndDirectoryTree(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"z-last.txt":    "last",
		"alpha.txt":     "first",
		"docs/guide.md": "# Guide\n",
	} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatalf("open ordinary directory: %v", err)
	}

	state := controller.Snapshot()
	if state.Project.Root != root || state.Project.Name != filepath.Base(root) {
		t.Fatalf("Project = %+v, want root %q", state.Project, root)
	}
	if state.Sidebar != app.SidebarExplorer {
		t.Fatalf("initial sidebar = %q, want Explorer", state.Sidebar)
	}
	wantTree := []app.Entry{
		{Path: "docs", Name: "docs", Directory: true, Children: []app.Entry{
			{Path: "docs/guide.md", Name: "guide.md"},
		}},
		{Path: "alpha.txt", Name: "alpha.txt"},
		{Path: "z-last.txt", Name: "z-last.txt"},
	}
	if !reflect.DeepEqual(state.Entries, wantTree) {
		t.Fatalf("Explorer tree = %#v, want %#v", state.Entries, wantTree)
	}
}

func TestSelectedTextCanBeEditedAndManuallySaved(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	original := "hello 世界 🌍" + "\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatalf("open text file: %v", err)
	}
	if got := controller.Snapshot().Document.Text; got != original {
		t.Fatalf("Document.Text = %q, want %q", got, original)
	}
	if controller.Snapshot().Document.Dirty {
		t.Fatal("newly opened document is dirty")
	}

	edited := "updated 中文 🚀" + "\nsecond line" + "\n"
	if err := controller.EditDocument(edited); err != nil {
		t.Fatalf("edit text: %v", err)
	}
	if !controller.Snapshot().Document.Dirty {
		t.Fatal("edited document is not marked dirty")
	}
	beforeSave, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(beforeSave) != original {
		t.Fatalf("edit wrote to disk before Save: %q", beforeSave)
	}

	if err := controller.SaveDocument(context.Background()); err != nil {
		t.Fatalf("manual Save: %v", err)
	}
	afterSave, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(afterSave) != edited {
		t.Fatalf("saved file = %q, want %q", afterSave, edited)
	}
	if controller.Snapshot().Document.Dirty {
		t.Fatal("document remains dirty after successful Save")
	}
}

func TestOpenDocumentCannotEscapeProjectRoot(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "project")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	secret := []byte("do not open")
	if err := os.WriteFile(filepath.Join(parent, "secret.txt"), secret, 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	if err := controller.OpenDocument(context.Background(), "../secret.txt"); err == nil {
		t.Fatal("opening a file outside the Project root succeeded")
	}
	if got := controller.Snapshot().Document.Path; got != "" {
		t.Fatalf("outside document was selected: %q", got)
	}
}

func TestOpeningAnotherProjectReplacesTheSingleWindowRoot(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	if err := os.WriteFile(filepath.Join(first, "first.txt"), []byte("first"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(second, "second.txt"), []byte("second"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "first.txt"); err != nil {
		t.Fatal(err)
	}

	if err := controller.OpenProject(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	state := controller.Snapshot()
	if state.Project.Root != second {
		t.Fatalf("Project.Root = %q, want replacement root %q", state.Project.Root, second)
	}
	if state.Document.Path != "" {
		t.Fatalf("previous Project document is still open: %+v", state.Document)
	}
	if len(state.Entries) != 1 || state.Entries[0].Path != "second.txt" {
		t.Fatalf("Explorer did not switch to replacement root: %+v", state.Entries)
	}
}

func TestFailedSavePreservesUnsavedChanges(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved edit"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := controller.SaveDocument(context.Background()); err == nil {
		t.Fatal("Save succeeded with a directory at the document path")
	}
	document := controller.Snapshot().Document
	if document.Text != "unsaved edit" || !document.Dirty {
		t.Fatalf("failed Save lost unsaved state: %+v", document)
	}
}

func TestControllerSupportsBackgroundCommandsWithUISnapshots(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewController()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 100 {
			_ = controller.EditDocument("background edit")
		}
	}()
	for {
		select {
		case <-done:
			return
		default:
			_ = controller.Snapshot()
		}
	}
}
func TestProjectStartsInExplorerAndSwitchesToSourceControl(t *testing.T) {
	controller, err := app.OpenProject(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()

	if got := controller.SourceControlState().Sidebar; got != app.Explorer {
		t.Fatalf("initial sidebar = %v, want Explorer", got)
	}
	controller.ShowSourceControl()
	if got := controller.SourceControlState().Sidebar; got != app.SourceControl {
		t.Fatalf("sidebar = %v, want Source Control", got)
	}
	controller.ShowExplorer()
	if got := controller.SourceControlState().Sidebar; got != app.Explorer {
		t.Fatalf("sidebar = %v, want Explorer", got)
	}
}

func TestSourceControlClassifiesRealGitChanges(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "staged.txt", "base\n")
	writeFile(t, root, "working.txt", "base\n")
	writeFile(t, root, "both.txt", "base\n")
	writeFile(t, root, "conflict.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")

	mainBranch := strings.TrimSpace(git(t, root, "branch", "--show-current"))
	git(t, root, "checkout", "-b", "other")
	writeFile(t, root, "conflict.txt", "other\n")
	git(t, root, "commit", "-am", "other")
	git(t, root, "checkout", mainBranch)
	writeFile(t, root, "conflict.txt", "main\n")
	git(t, root, "commit", "-am", "main")
	if out, err := runGit(root, "merge", "other"); err == nil {
		t.Fatalf("merge unexpectedly succeeded: %s", out)
	}

	writeFile(t, root, "staged.txt", "staged\n")
	git(t, root, "add", "staged.txt")
	writeFile(t, root, "working.txt", "working\n")
	writeFile(t, root, "both.txt", "staged\n")
	git(t, root, "add", "both.txt")
	writeFile(t, root, "both.txt", "working\n")
	writeFile(t, root, "new.txt", "untracked\n")

	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading
	})

	want := []app.Change{
		{Path: "both.txt", Area: app.WorkingTree, Status: app.Modified},
		{Path: "working.txt", Area: app.WorkingTree, Status: app.Modified},
		{Path: "both.txt", Area: app.Staged, Status: app.Modified},
		{Path: "staged.txt", Area: app.Staged, Status: app.Modified},
		{Path: "new.txt", Area: app.Untracked, Status: app.Added},
		{Path: "conflict.txt", Area: app.Conflicts, Status: app.Conflict},
	}
	if !reflect.DeepEqual(state.Changes, want) {
		t.Fatalf("changes = %#v, want %#v\nraw status: %q", state.Changes, want, git(t, root, "status", "--porcelain=v1", "-z", "--untracked-files=all"))
	}
}

func TestSelectedWorkingTreeChangeLoadsStructuredSplitDiff(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "alpha\nbeta\ngamma\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "alpha\nbeta changed\ngamma\ndelta\n")

	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return !state.Loading
	})
	if len(state.Changes) != 1 {
		t.Fatalf("changes = %#v, want one", state.Changes)
	}
	controller.SelectChange(state.Changes[0])
	state = waitForSourceControl(t, controller, func(state app.SourceControlState) bool {
		return state.Diff != nil && !state.DiffLoading
	})

	diff := state.Diff
	if diff.Path != "note.txt" || diff.Area != app.WorkingTree || diff.Layout != app.Split {
		t.Fatalf("diff identity/options = %#v", diff)
	}
	want := []app.DiffHunk{{
		OldStart: 1, OldLines: 3, NewStart: 1, NewLines: 4,
		Lines: []app.DiffLine{
			{Kind: app.ContextLine, Text: "alpha", OldNumber: 1, NewNumber: 1},
			{Kind: app.DeletedLine, Text: "beta", OldNumber: 2},
			{Kind: app.AddedLine, Text: "beta changed", NewNumber: 2},
			{Kind: app.ContextLine, Text: "gamma", OldNumber: 3, NewNumber: 3},
			{Kind: app.AddedLine, Text: "delta", NewNumber: 4},
		},
	}}
	if !reflect.DeepEqual(diff.Hunks, want) {
		t.Fatalf("hunks = %#v, want %#v", diff.Hunks, want)
	}
}

func TestProjectRootIsAbsolute(t *testing.T) {
	root := t.TempDir()
	controller, err := app.OpenProject(filepath.Join(root, "."))
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if got := controller.SourceControlState().Project.Root; !filepath.IsAbs(got) {
		t.Fatalf("project root = %q, want absolute", got)
	}
}

func git(t *testing.T, root string, args ...string) string {
	t.Helper()
	out, err := runGit(root, args...)
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return out
}

func runGit(root string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func writeFile(t *testing.T, root, name, contents string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func waitForSourceControl(t *testing.T, controller *app.Controller, predicate func(app.SourceControlState) bool) app.SourceControlState {
	t.Helper()
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	for {
		state := controller.SourceControlState()
		if predicate(state) {
			return state
		}
		select {
		case <-controller.Updates():
		case <-deadline.C:
			t.Fatalf("timed out waiting for Source Control; last state: %#v", state)
		}
	}
}

func TestDiffLayoutCanSwitchBetweenSplitAndInline(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "old\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "new\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 1 })
	controller.SelectChange(state.Changes[0])
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.DiffLoading && s.Diff != nil })
	controller.SetDiffLayout(app.Inline)
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return s.Diff != nil && s.Diff.Layout == app.Inline })
	if state.Diff.Layout != app.Inline {
		t.Fatalf("layout = %v, want Inline", state.Diff.Layout)
	}
}

func TestIgnoreWhitespaceReloadsTheSelectedDiff(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "one\ntwo\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "one \ntwo\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 1 })
	controller.SelectChange(state.Changes[0])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.DiffLoading && s.Diff != nil })
	if len(state.Diff.Hunks) != 1 {
		t.Fatalf("initial hunks = %d, want 1", len(state.Diff.Hunks))
	}
	controller.ToggleIgnoreWhitespace()
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.IgnoreWhitespace
	})
	if len(state.Diff.Hunks) != 0 {
		t.Fatalf("whitespace-only diff has %d hunks, want 0", len(state.Diff.Hunks))
	}
}

func TestExpandDiffContextLoadsTheWholeFile(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	var base strings.Builder
	for i := 1; i <= 20; i++ {
		fmt.Fprintf(&base, "line %02d\n", i)
	}
	writeFile(t, root, "note.txt", base.String())
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", strings.Replace(base.String(), "line 10", "line 10 changed", 1))
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 1 })
	controller.SelectChange(state.Changes[0])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.DiffLoading && s.Diff != nil })
	if len(state.Diff.Hunks[0].Lines) != 8 {
		t.Fatalf("initial hunk has %d lines, want 8", len(state.Diff.Hunks[0].Lines))
	}
	controller.ExpandDiffContext()
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.ContextLines > 3
	})
	if got := len(state.Diff.Hunks[0].Lines); got != 21 {
		t.Fatalf("expanded hunk has %d lines, want whole file plus replacement = 21", got)
	}
	if state.Diff.Hunks[0].Lines[0].Text != "line 01" {
		t.Fatalf("expanded diff starts at %q", state.Diff.Hunks[0].Lines[0].Text)
	}
}

func TestConflictSelectionLoadsWorkingResolutionDiff(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	git(t, root, "checkout", "-b", "theirs")
	writeFile(t, root, "note.txt", "theirs\n")
	git(t, root, "commit", "-am", "theirs")
	git(t, root, "checkout", "-")
	writeFile(t, root, "note.txt", "ours\n")
	git(t, root, "commit", "-am", "ours")
	if _, err := runGit(root, "merge", "theirs"); err == nil {
		t.Fatal("merge unexpectedly succeeded")
	}
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 1 })
	if state.Changes[0].Area != app.Conflicts {
		t.Fatalf("area = %v, want Conflicts", state.Changes[0].Area)
	}
	controller.SelectChange(state.Changes[0])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.DiffLoading })
	if state.Diff == nil || len(state.Diff.Hunks) == 0 {
		t.Fatalf("conflict diff = %#v, want structured resolution diff", state.Diff)
	}
}

func TestGitFailurePublishesExpandableDiagnostic(t *testing.T) {
	controller, err := app.OpenProject(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading })
	if state.IsRepository {
		t.Fatal("ordinary directory reported as a repository")
	}
	if state.Notification == nil {
		t.Fatal("Git failure produced no notification")
	}
	if !strings.Contains(state.Notification.Summary, "Source Control") {
		t.Fatalf("summary = %q", state.Notification.Summary)
	}
	if !strings.Contains(state.Notification.Detail, "not a git repository") || !strings.Contains(state.Notification.Detail, "git --no-optional-locks status") {
		t.Fatalf("diagnostic lacks command or Git stderr: %q", state.Notification.Detail)
	}
}

func TestRapidSelectionNeverPublishesAnObsoleteDiff(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	var large strings.Builder
	for i := 0; i < 5000; i++ {
		fmt.Fprintf(&large, "old line %04d\n", i)
	}
	writeFile(t, root, "large.txt", large.String())
	writeFile(t, root, "small.txt", "small old\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "large.txt", strings.Replace(large.String(), "old line", "new line", -1))
	writeFile(t, root, "small.txt", "small new\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 2 })
	returned := make(chan struct{})
	go func() {
		controller.SelectChange(state.Changes[0])
		controller.SelectChange(state.Changes[1])
		close(returned)
	}()
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("selecting a large diff blocked the caller")
	}
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.Path == "small.txt"
	})
	for i := 0; i < 20; i++ {
		time.Sleep(10 * time.Millisecond)
		state = controller.SourceControlState()
		if state.Diff == nil || state.Diff.Path != "small.txt" || state.Selected == nil || state.Selected.Path != "small.txt" {
			t.Fatalf("obsolete diff replaced current selection: selected=%+v diff=%+v", state.Selected, state.Diff)
		}
	}
}

func TestStagedAndUntrackedSelectionsLoadTheirOwnDiffs(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "staged.txt", "before\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "staged.txt", "after\n")
	git(t, root, "add", "staged.txt")
	writeFile(t, root, "new.txt", "untracked content\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 2 })
	for _, change := range state.Changes {
		controller.SelectChange(change)
		loaded := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.DiffLoading && s.Diff != nil })
		if loaded.Diff.Path != change.Path || loaded.Diff.Area != change.Area || len(loaded.Diff.Hunks) != 1 {
			t.Fatalf("selected %+v, loaded %+v", change, loaded.Diff)
		}
		if change.Area == app.Untracked && loaded.Diff.Hunks[0].Lines[0].Kind != app.AddedLine {
			t.Fatalf("untracked diff did not compare against empty file: %+v", loaded.Diff.Hunks[0].Lines)
		}
	}
}
func TestWorkingTreeDiffEditsSaveThroughTheSharedDocument(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "before\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "agent edit\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 1 })
	controller.SelectChange(state.Changes[0])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.DiffLoading && s.Diff != nil })
	if !state.Diff.Editable || state.Diff.CurrentText != "agent edit\n" || state.Diff.OldText != "before\n" {
		t.Fatalf("editable diff contents = %#v", state.Diff)
	}
	if state.Document.Path != "note.txt" || state.Document.Text != "agent edit\n" {
		t.Fatalf("selected diff did not open the shared Text Editor document: %+v", state.Document)
	}

	if err := controller.EditDiff("human correction\nsecond line\n"); err != nil {
		t.Fatal(err)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "agent edit\n" {
		t.Fatalf("editing diff wrote disk before Save: %q", got)
	}
	if err := controller.SaveDiff(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "human correction\nsecond line\n" {
		t.Fatalf("saved diff file = %q", got)
	}
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && !s.DiffLoading && s.Diff != nil && s.Diff.CurrentText == "human correction\nsecond line\n"
	})
	if state.Document.Text != state.Diff.CurrentText || state.Document.Dirty || state.Diff.Dirty {
		t.Fatalf("Text Editor and saved diff disagree: document=%+v diff=%+v", state.Document, state.Diff)
	}
	if diff := git(t, root, "diff", "--", "note.txt"); !strings.Contains(diff, "+human correction") || strings.Contains(diff, "+agent edit") {
		t.Fatalf("Git diff did not refresh to saved contents:\n%s", diff)
	}
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return contents
}
func TestStageChangeMovesTheSavedFileIntoTheRealGitIndex(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "before\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "ready to stage\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 1 })

	if err := controller.StageChange(context.Background(), state.Changes[0]); err != nil {
		t.Fatal(err)
	}
	if got := git(t, root, "diff", "--cached", "--", "note.txt"); !strings.Contains(got, "+ready to stage") {
		t.Fatalf("staged diff = %q", got)
	}
	if got := git(t, root, "diff", "--", "note.txt"); got != "" {
		t.Fatalf("working tree still differs from index: %q", got)
	}
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.Staged && s.Selected != nil && s.Selected.Area == app.Staged && s.Diff != nil && !s.DiffLoading
	})
	if state.Diff.CurrentText != "ready to stage\n" {
		t.Fatalf("selected staged diff = %#v", state.Diff)
	}
}
func TestUnstageChangeRestoresTheIndexWithoutRevertingWorkingText(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "staged\n")
	git(t, root, "add", "note.txt")
	writeFile(t, root, "note.txt", "working after staging\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		for _, change := range s.Changes {
			if change.Area == app.Staged {
				return !s.Loading
			}
		}
		return false
	})
	staged := state.Changes[0]
	if staged.Area != app.Staged {
		staged = state.Changes[1]
	}

	if err := controller.UnstageChange(context.Background(), staged); err != nil {
		t.Fatal(err)
	}
	if got := git(t, root, "show", ":note.txt"); got != "base\n" {
		t.Fatalf("index after unstage = %q", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "working after staging\n" {
		t.Fatalf("unstage changed working text = %q", got)
	}
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && len(s.Changes) == 1 && s.Changes[0].Area == app.WorkingTree && s.Diff != nil && !s.DiffLoading
	})
	if state.Diff.CurrentText != "working after staging\n" {
		t.Fatalf("working diff after unstage = %#v", state.Diff)
	}
}
func TestStageChangeRejectsUnsavedDiffWithoutTouchingTheIndex(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "saved working\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 1 })
	controller.SelectChange(state.Changes[0])
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return s.Diff != nil && !s.DiffLoading })
	if err := controller.EditDiff("unsaved human work\n"); err != nil {
		t.Fatal(err)
	}

	err = controller.StageChange(context.Background(), state.Changes[0])
	if err == nil || !strings.Contains(err.Error(), "unsaved") {
		t.Fatalf("StageChange error = %v, want unsaved-edit protection", err)
	}
	if got := git(t, root, "show", ":note.txt"); got != "base\n" {
		t.Fatalf("index changed despite unsaved edit: %q", got)
	}
	if got := controller.Snapshot().Document.Text; got != "unsaved human work\n" {
		t.Fatalf("unsaved edit was lost: %q", got)
	}
}
func TestSwitchingDiffFilesPreservesEachUnsavedEdit(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "a.txt", "a base\n")
	writeFile(t, root, "b.txt", "b base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "a.txt", "a agent\n")
	writeFile(t, root, "b.txt", "b agent\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 2 })
	controller.SelectChange(state.Changes[0])
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return s.Diff != nil && s.Diff.Path == "a.txt" && !s.DiffLoading })
	if err := controller.EditDiff("a unsaved human\n"); err != nil {
		t.Fatal(err)
	}
	controller.SelectChange(state.Changes[1])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return s.Diff != nil && s.Diff.Path == "b.txt" && !s.DiffLoading })
	if state.Document.Text != "b agent\n" || state.Document.Dirty {
		t.Fatalf("second file did not open cleanly: %+v", state.Document)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "a.txt"))); got != "a agent\n" {
		t.Fatalf("switching files wrote unsaved text: %q", got)
	}
	controller.SelectChange(state.Changes[0])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return s.Diff != nil && s.Diff.Path == "a.txt" && !s.DiffLoading })
	if state.Document.Text != "a unsaved human\n" || !state.Document.Dirty || state.Diff.CurrentText != "a unsaved human\n" || !state.Diff.Dirty {
		t.Fatalf("first file draft was not restored: document=%+v diff=%+v", state.Document, state.Diff)
	}
}
func TestDiscardRequiresConfirmationAndRestoresWorkingTreeFromIndex(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "safe base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "disposable agent edit\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 1 })

	confirmation, err := controller.RequestDiscard(state.Changes[0])
	if err != nil {
		t.Fatal(err)
	}
	if confirmation.Path != "note.txt" || !strings.Contains(confirmation.Impact, "working-tree") {
		t.Fatalf("discard confirmation = %+v", confirmation)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "disposable agent edit\n" {
		t.Fatalf("requesting confirmation changed the file: %q", got)
	}
	controller.CancelDiscard()
	if err := controller.ConfirmDiscard(context.Background(), confirmation); err == nil {
		t.Fatal("canceled discard was still confirmed")
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "disposable agent edit\n" {
		t.Fatalf("cancel changed the file: %q", got)
	}
	confirmation, err = controller.RequestDiscard(state.Changes[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.ConfirmDiscard(context.Background(), confirmation); err != nil {
		t.Fatal(err)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "safe base\n" {
		t.Fatalf("discard did not restore index contents: %q", got)
	}
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading })
	if len(state.Changes) != 0 || state.Diff != nil {
		t.Fatalf("discarded change remains in Source Control: %+v", state)
	}
}
func TestConfirmedDiscardDeletesOnlyTheUntrackedFile(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	writeFile(t, root, "new.txt", "not in Git\n")
	writeFile(t, root, "keep.txt", "also untracked\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 2 })
	confirmation, err := controller.RequestDiscard(state.Changes[1])
	if err != nil {
		t.Fatal(err)
	}
	if confirmation.Path != "new.txt" || !strings.Contains(confirmation.Impact, "Permanently delete untracked file") {
		t.Fatalf("untracked impact = %q", confirmation.Impact)
	}
	if err := controller.ConfirmDiscard(context.Background(), confirmation); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "new.txt")); !os.IsNotExist(err) {
		t.Fatalf("untracked file still exists or stat failed unexpectedly: %v", err)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "keep.txt"))); got != "also untracked\n" {
		t.Fatalf("unrelated untracked file changed: %q", got)
	}
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 1 })
	if state.Changes[0].Path != "keep.txt" {
		t.Fatalf("remaining changes = %+v", state.Changes)
	}
}
func TestGitMutationsProtectUnsavedEditsForTheSamePath(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "staged\n")
	git(t, root, "add", "note.txt")
	writeFile(t, root, "note.txt", "saved working\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 2 })
	working, staged := state.Changes[0], state.Changes[1]
	controller.SelectChange(working)
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return s.Diff != nil && !s.DiffLoading })
	if err := controller.EditDiff("precious unsaved\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.UnstageChange(context.Background(), staged); err == nil || !strings.Contains(err.Error(), "unsaved") {
		t.Fatalf("UnstageChange error = %v, want unsaved-edit protection", err)
	}
	if _, err := controller.RequestDiscard(working); err == nil || !strings.Contains(err.Error(), "unsaved") {
		t.Fatalf("RequestDiscard error = %v, want unsaved-edit protection", err)
	}
	if got := git(t, root, "show", ":note.txt"); got != "staged\n" {
		t.Fatalf("protected operations changed index: %q", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "saved working\n" {
		t.Fatalf("protected operations wrote working file: %q", got)
	}
	if got := controller.Snapshot().Document.Text; got != "precious unsaved\n" {
		t.Fatalf("protected operations lost draft: %q", got)
	}
}
func TestStagedDiffSaveUpdatesOnlyTheIndexBlob(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "staged\n")
	git(t, root, "add", "note.txt")
	writeFile(t, root, "note.txt", "different working version\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 2 })
	controller.SelectChange(state.Changes[1])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return s.Diff != nil && s.Diff.Area == app.Staged && !s.DiffLoading })
	if !state.Diff.Editable || state.Diff.OldText != "base\n" || state.Diff.CurrentText != "staged\n" {
		t.Fatalf("staged diff is not an editable index view: %#v", state.Diff)
	}
	if err := controller.EditDiff("corrected staged version\n"); err != nil {
		t.Fatal(err)
	}
	if err := controller.SaveDiff(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := git(t, root, "show", ":note.txt"); got != "corrected staged version\n" {
		t.Fatalf("index blob = %q", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, "note.txt"))); got != "different working version\n" {
		t.Fatalf("saving staged diff overwrote working file: %q", got)
	}
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.Loading && s.Diff != nil && !s.DiffLoading && s.Diff.Area == app.Staged && s.Diff.CurrentText == "corrected staged version\n"
	})
	if state.Document.Dirty || state.Diff.Dirty {
		t.Fatalf("saved staged diff remains dirty: document=%+v diff=%+v", state.Document, state.Diff)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if got := controller.Snapshot().Document.Text; got != "different working version\n" {
		t.Fatalf("Text Editor did not return to working version: %q", got)
	}
}
func TestDiffOptionsAndUnsavedTextSurviveFileSelection(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "a.txt", "a old\n")
	writeFile(t, root, "b.txt", "b old\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "a.txt", "a new\n")
	writeFile(t, root, "b.txt", "b new\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 2 })
	controller.SelectChange(state.Changes[0])
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return s.Diff != nil && s.Diff.Path == "a.txt" && !s.DiffLoading })
	controller.SetDiffLayout(app.Inline)
	controller.ToggleIgnoreWhitespace()
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return s.Diff != nil && s.Diff.IgnoreWhitespace && !s.DiffLoading })
	controller.ExpandDiffContext()
	waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return s.Diff != nil && s.Diff.ContextLines > 3 && !s.DiffLoading })
	if err := controller.EditDiff("a precious draft\n"); err != nil {
		t.Fatal(err)
	}
	state = controller.Snapshot()
	controller.SelectChange(state.Changes[1])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return s.Diff != nil && s.Diff.Path == "b.txt" && !s.DiffLoading })
	if state.Diff.Layout != app.Inline || !state.Diff.IgnoreWhitespace || state.Diff.ContextLines <= 3 {
		t.Fatalf("diff options reset across files: %+v", state.Diff)
	}
	controller.SelectChange(state.Changes[0])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return s.Diff != nil && s.Diff.Path == "a.txt" && !s.DiffLoading })
	if state.Document.Text != "a precious draft\n" || !state.Document.Dirty || !state.Diff.Dirty {
		t.Fatalf("draft lost after round trip: document=%+v diff=%+v", state.Document, state.Diff)
	}
}
