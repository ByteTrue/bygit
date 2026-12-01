package app_test

import (
	"context"
	"errors"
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

	controller := app.NewControllerWithStateDir(t.TempDir())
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
	controller := app.NewControllerWithStateDir(t.TempDir())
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
	controller := app.NewControllerWithStateDir(t.TempDir())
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
	controller := app.NewControllerWithStateDir(t.TempDir())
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
	controller := app.NewControllerWithStateDir(t.TempDir())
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
	controller := app.NewControllerWithStateDir(t.TempDir())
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

func TestSourceControlGroupsDeletedAndRenamedPaths(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	for name, contents := range map[string]string{
		"deleted-worktree.txt": "delete from worktree\n",
		"deleted-staged.txt":   "delete from index\n",
		"old-name.txt":         "rename this exact unique content\n",
	} {
		writeFile(t, root, name, contents)
	}
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")

	if err := os.Remove(filepath.Join(root, "deleted-worktree.txt")); err != nil {
		t.Fatal(err)
	}
	git(t, root, "rm", "-q", "deleted-staged.txt")
	git(t, root, "mv", "old-name.txt", "new-name.txt")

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
		{Path: "deleted-worktree.txt", Area: app.WorkingTree, Status: app.Deleted},
		{Path: "deleted-staged.txt", Area: app.Staged, Status: app.Deleted},
		{Path: "new-name.txt", OldPath: "old-name.txt", Area: app.Staged, Status: app.Renamed},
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

// diffViewLines renders a structured diff as unified-diff lines so it can be
// compared byte for byte with the output of the same Git diff command.
func diffViewLines(diff *app.DiffView) []string {
	var lines []string
	for _, hunk := range diff.Hunks {
		lines = append(lines, fmt.Sprintf("@@ -%d,%d +%d,%d @@", hunk.OldStart, hunk.OldLines, hunk.NewStart, hunk.NewLines))
		for _, line := range hunk.Lines {
			prefix := " "
			switch line.Kind {
			case app.DeletedLine:
				prefix = "-"
			case app.AddedLine:
				prefix = "+"
			}
			lines = append(lines, prefix+line.Text)
		}
	}
	return lines
}

// gitDiffLines keeps the hunk headers and body lines from real git diff output,
// dropping the file headers that the structured diff does not carry.
func gitDiffLines(output string) []string {
	var lines []string
	for _, line := range strings.Split(output, "\n") {
		switch {
		case strings.HasPrefix(line, "@@"):
			lines = append(lines, line)
		case strings.HasPrefix(line, "--- "), strings.HasPrefix(line, "+++ "):
			continue
		case strings.HasPrefix(line, "+"), strings.HasPrefix(line, "-"), strings.HasPrefix(line, " "):
			lines = append(lines, line)
		}
	}
	return lines
}

func TestIgnoreWhitespaceDoubleToggleMatchesGitDiff(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "alpha\nbeta\ngamma\ndelta\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	writeFile(t, root, "note.txt", "alpha   \nbeta changed\ngamma\ndelta\n")

	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	controller.RefreshSourceControl()
	state := waitForSourceControl(t, controller, func(s app.SourceControlState) bool { return !s.Loading && len(s.Changes) == 1 })
	controller.SelectChange(state.Changes[0])
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.Path == "note.txt"
	})
	if len(state.Diff.Hunks) != 1 || state.Diff.IgnoreWhitespace {
		t.Fatalf("initial diff: %d hunks, ignore whitespace %v", len(state.Diff.Hunks), state.Diff.IgnoreWhitespace)
	}
	plainOutput := git(t, root, "diff", "--no-ext-diff", "--no-textconv", "--no-color", "--find-renames", "--unified=3", "--", "note.txt")
	ignoredOutput := git(t, root, "diff", "--no-ext-diff", "--no-textconv", "--no-color", "--find-renames", "--ignore-all-space", "--unified=3", "--", "note.txt")
	if got, want := strings.Join(diffViewLines(state.Diff), "\n"), strings.Join(gitDiffLines(plainOutput), "\n"); got != want {
		t.Fatalf("initial diff does not match git diff:\ngot:\n%s\nwant:\n%s", got, want)
	}
	plainSnapshot := state.Diff.Snapshot

	// Two rapid toggles from the plain state must both take effect, returning
	// to the exact whitespace-sensitive Git output rather than dropping the
	// second toggle while the first reload is still in flight.
	controller.ToggleIgnoreWhitespace()
	controller.ToggleIgnoreWhitespace()
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil
	})
	if state.Diff.IgnoreWhitespace {
		t.Fatal("two rapid toggles left whitespace ignored; the second toggle was dropped")
	}
	if got, want := strings.Join(diffViewLines(state.Diff), "\n"), strings.Join(gitDiffLines(plainOutput), "\n"); got != want {
		t.Fatalf("double-toggle diff does not match git diff:\ngot:\n%s\nwant:\n%s", got, want)
	}
	if state.Diff.Snapshot != plainSnapshot {
		t.Fatalf("double toggle changed diff content: %q -> %q", plainSnapshot, state.Diff.Snapshot)
	}

	controller.ToggleIgnoreWhitespace()
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil && s.Diff.IgnoreWhitespace
	})
	if got, want := strings.Join(diffViewLines(state.Diff), "\n"), strings.Join(gitDiffLines(ignoredOutput), "\n"); got != want {
		t.Fatalf("ignored-whitespace diff does not match git diff --ignore-all-space:\ngot:\n%s\nwant:\n%s", got, want)
	}

	// Two rapid toggles from the ignored state must land back on the ignored
	// content, not on a stale snapshot of the previous load.
	controller.ToggleIgnoreWhitespace()
	controller.ToggleIgnoreWhitespace()
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return !s.DiffLoading && s.Diff != nil
	})
	if !state.Diff.IgnoreWhitespace {
		t.Fatal("two rapid toggles from ignored state left whitespace visible")
	}
	if got, want := strings.Join(diffViewLines(state.Diff), "\n"), strings.Join(gitDiffLines(ignoredOutput), "\n"); got != want {
		t.Fatalf("double-toggle ignored diff does not match git diff --ignore-all-space:\ngot:\n%s\nwant:\n%s", got, want)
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
	state = waitForSourceControl(t, controller, func(s app.SourceControlState) bool {
		return s.Diff != nil && s.Diff.Area == app.Staged && !s.DiffLoading
	})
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

type fakeSystem struct {
	locale string
	dark   bool
}

func (s *fakeSystem) Locale() string  { return s.locale }
func (s *fakeSystem) DarkTheme() bool { return s.dark }

func TestControllerFallsBackToEnglishForUnsupportedLocales(t *testing.T) {
	for _, locale := range []string{"fr-FR", "zh-Hant", "not a locale", ""} {
		t.Run(locale, func(t *testing.T) {
			controller, err := app.NewControllerWithOptions(app.Options{
				ConfigDir: t.TempDir(),
				System:    &fakeSystem{locale: locale},
			})
			if err != nil {
				t.Fatal(err)
			}
			state := controller.State()
			if state.Language != app.English || state.Messages.Text(app.KeyPreferences) != "Preferences" {
				t.Fatalf("locale %q produced language %q and label %q, want English fallback", locale, state.Language, state.Messages.Text(app.KeyPreferences))
			}
		})
	}
}

func TestSystemLanguageChangeRefreshesShellLabels(t *testing.T) {
	system := &fakeSystem{locale: "en-US"}
	controller, err := app.NewControllerWithOptions(app.Options{ConfigDir: t.TempDir(), System: system})
	if err != nil {
		t.Fatal(err)
	}
	if got := controller.State().Messages; got.Text(app.KeyCommands) != "Commands" || got.Text(app.KeyEditorFontSize) != "Editor font size" || got.Text(app.KeySave) != "Save" {
		t.Fatalf("English shell labels = %+v", got)
	}

	system.locale = "zh-Hans"
	controller.RefreshSystem()
	if got := controller.State().Messages; got.Text(app.KeyCommands) != "命令" || got.Text(app.KeyEditorFontSize) != "编辑器字体大小" || got.Text(app.KeySave) != "存储" {
		t.Fatalf("Simplified Chinese shell labels = %+v", got)
	}
}

func TestMenuMessagesAreLocalized(t *testing.T) {
	system := &fakeSystem{locale: "en-US"}
	controller, err := app.NewControllerWithOptions(app.Options{ConfigDir: t.TempDir(), System: system})
	if err != nil {
		t.Fatal(err)
	}
	if got := controller.State().Messages; got.Text(app.KeyNewWindow) != "New Window" || got.Text(app.KeyOpenProjectInNewWindow) != "Open Project in New Window…" {
		t.Fatalf("English menu labels = %q / %q", got.Text(app.KeyNewWindow), got.Text(app.KeyOpenProjectInNewWindow))
	}

	system.locale = "zh-Hans"
	controller.RefreshSystem()
	if got := controller.State().Messages; got.Text(app.KeyNewWindow) != "新建窗口" || got.Text(app.KeyOpenProjectInNewWindow) != "在新窗口中打开项目…" {
		t.Fatalf("Simplified Chinese menu labels = %q / %q", got.Text(app.KeyNewWindow), got.Text(app.KeyOpenProjectInNewWindow))
	}
}

func TestBuiltInCommandsAreLocalizableSearchableAndExecutable(t *testing.T) {
	controller, err := app.NewControllerWithOptions(app.Options{ConfigDir: t.TempDir(), System: &fakeSystem{locale: "zh-Hans-CN"}})
	if err != nil {
		t.Fatal(err)
	}

	commands := controller.Commands("偏好")
	if len(commands) != 1 || commands[0].ID != app.CommandPreferences || commands[0].Title != "偏好设置" || !commands[0].Enabled {
		t.Fatalf("Commands(偏好) = %+v, want enabled localized Preferences", commands)
	}
	effect, err := controller.ExecuteCommand(app.CommandPreferences)
	if err != nil {
		t.Fatal(err)
	}
	if effect != app.OpenPreferences {
		t.Fatalf("ExecuteCommand effect = %q, want %q", effect, app.OpenPreferences)
	}
	if _, err := controller.ExecuteCommand(app.CommandID("not-a-command")); !errors.Is(err, app.ErrUnknownCommand) {
		t.Fatalf("unknown command error = %v, want ErrUnknownCommand", err)
	}
}

func TestInvalidTypographyDoesNotReplaceSavedPreferences(t *testing.T) {
	configDir := t.TempDir()
	controller, err := app.NewControllerWithOptions(app.Options{ConfigDir: configDir, System: &fakeSystem{locale: "en"}})
	if err != nil {
		t.Fatal(err)
	}
	valid := app.Preferences{EditorFontSize: 16, EditorLineHeight: 1.6}
	if err := controller.UpdatePreferences(valid); err != nil {
		t.Fatal(err)
	}

	invalid := app.Preferences{EditorFontSize: 9, EditorLineHeight: 1.6}
	if err := controller.UpdatePreferences(invalid); !errors.Is(err, app.ErrInvalidPreferences) {
		t.Fatalf("UpdatePreferences error = %v, want ErrInvalidPreferences", err)
	}
	if got := controller.State().Preferences; got != valid {
		t.Fatalf("preferences after rejected update = %+v, want %+v", got, valid)
	}
	reopened, err := app.NewControllerWithOptions(app.Options{ConfigDir: configDir, System: &fakeSystem{locale: "en"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.State().Preferences; got != valid {
		t.Fatalf("saved preferences after rejected update = %+v, want %+v", got, valid)
	}
}

func TestTypographyPreferencesAreSharedAcrossProjectsAndWindows(t *testing.T) {
	configDir := t.TempDir()
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: configDir,
		System:    &fakeSystem{locale: "en-US"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defaults := controller.State().Preferences
	if defaults.EditorFontSize != 13 || defaults.EditorLineHeight != 1.5 {
		t.Fatalf("defaults = %+v, want font size 13 and line height 1.5", defaults)
	}

	want := app.Preferences{EditorFontSize: 18, EditorLineHeight: 1.8}
	if err := controller.UpdatePreferences(want); err != nil {
		t.Fatal(err)
	}
	if got := controller.State().Preferences; got != want {
		t.Fatalf("updated preferences = %+v, want %+v", got, want)
	}

	anotherWindow, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: configDir,
		System:    &fakeSystem{locale: "en-US"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := anotherWindow.State().Preferences; got != want {
		t.Fatalf("preferences in another Project/window = %+v, want %+v", got, want)
	}
}

func TestControllerFollowsSystemLightAndDarkTheme(t *testing.T) {
	system := &fakeSystem{locale: "en-US", dark: true}
	controller, err := app.NewControllerWithOptions(app.Options{ConfigDir: t.TempDir(), System: system})
	if err != nil {
		t.Fatal(err)
	}
	if got := controller.State().Appearance; got.Source != app.ThemeSystem || !got.Dark {
		t.Fatalf("initial appearance = %+v, want dark system theme", got)
	}

	system.dark = false
	controller.RefreshSystem()
	if got := controller.State().Appearance; got.Source != app.ThemeSystem || got.Dark {
		t.Fatalf("updated appearance = %+v, want light system theme", got)
	}
}

func TestControllerFollowsSimplifiedChineseSystemLocale(t *testing.T) {
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(),
		System:    &fakeSystem{locale: "zh-CN"},
	})
	if err != nil {
		t.Fatal(err)
	}

	state := controller.State()
	if state.Language != app.SimplifiedChinese {
		t.Fatalf("language = %q, want %q", state.Language, app.SimplifiedChinese)
	}
	if state.Messages.Text(app.KeyPreferences) != "偏好设置" {
		t.Fatalf("preferences label = %q, want 偏好设置", state.Messages.Text(app.KeyPreferences))
	}
}

func TestTabsKeepIndependentUnsavedTextWhenSwitching(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{"a.txt": "alpha", "b.txt": "beta"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("alpha draft"); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "b.txt"); err != nil {
		t.Fatal(err)
	}

	state := controller.Snapshot()
	if len(state.Documents) != 2 || state.Document.Path != "b.txt" {
		t.Fatalf("open tabs = %+v, active = %+v", state.Documents, state.Document)
	}
	if state.Documents[0].Text != "alpha draft" || !state.Documents[0].Dirty {
		t.Fatalf("first tab lost its unsaved text: %+v", state.Documents[0])
	}
	if err := controller.SelectDocument("a.txt"); err != nil {
		t.Fatalf("switch tab: %v", err)
	}
	if got := controller.Snapshot().Document; got.Text != "alpha draft" || !got.Dirty {
		t.Fatalf("switched tab = %+v, want preserved draft", got)
	}
}

func TestDirtyTabCloseRequiresConfirmationAndCanSave(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("draft"); err != nil {
		t.Fatal(err)
	}

	closed, err := controller.RequestCloseDocument("note.txt")
	if err != nil {
		t.Fatal(err)
	}
	if closed || controller.Snapshot().CloseRequest == nil {
		t.Fatalf("dirty close = %v, confirmation = %+v", closed, controller.Snapshot().CloseRequest)
	}
	if err := controller.ResolveClose(app.CloseCancel); err != nil {
		t.Fatal(err)
	}
	if len(controller.Snapshot().Documents) != 1 || !controller.Snapshot().Document.Dirty {
		t.Fatal("canceling close discarded the dirty tab")
	}

	if _, err := controller.RequestCloseDocument("note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.ResolveClose(app.CloseSave); err != nil {
		t.Fatalf("confirm Save and close: %v", err)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "draft" || len(controller.Snapshot().Documents) != 0 {
		t.Fatalf("confirmed close saved %q with tabs %+v", contents, controller.Snapshot().Documents)
	}
}

func TestDirtyWindowCloseConfirmsAndSavesAllTabs(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{"a.txt": "alpha", "b.txt": "beta"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := controller.OpenDocument(context.Background(), name); err != nil {
			t.Fatal(err)
		}
		if err := controller.EditDocument(name + " draft"); err != nil {
			t.Fatal(err)
		}
	}

	closed, err := controller.RequestCloseWindow()
	if err != nil || closed {
		t.Fatalf("dirty window close = %v, %v", closed, err)
	}
	request := controller.Snapshot().CloseRequest
	if request == nil || request.Scope != app.CloseWindowScope || len(request.Paths) != 2 {
		t.Fatalf("window confirmation = %+v", request)
	}
	if err := controller.ResolveClose(app.CloseCancel); err != nil {
		t.Fatal(err)
	}
	if controller.Snapshot().CloseRequest != nil {
		t.Fatal("cancel did not clear window confirmation")
	}

	if _, err := controller.RequestCloseWindow(); err != nil {
		t.Fatal(err)
	}
	if err := controller.ResolveClose(app.CloseSave); err != nil {
		t.Fatalf("Save All: %v", err)
	}
	for name, want := range map[string]string{"a.txt": "a.txt draft", "b.txt": "b.txt draft"} {
		contents, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(contents) != want {
			t.Fatalf("%s = %q, want %q", name, contents, want)
		}
	}
	for _, document := range controller.Snapshot().Documents {
		if document.Dirty {
			t.Fatalf("Save All left %s dirty", document.Path)
		}
	}
	closed, err = controller.RequestCloseWindow()
	if err != nil || !closed {
		t.Fatalf("clean window close = %v, %v", closed, err)
	}
}

func TestProjectSessionRestoresTabsSidebarAndWindowFromDisk(t *testing.T) {
	stateDir := t.TempDir()
	first := t.TempDir()
	second := t.TempDir()
	for _, root := range []string{first, second} {
		for _, name := range []string{"a.txt", "b.txt"} {
			if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := controller.OpenDocument(context.Background(), name); err != nil {
			t.Fatal(err)
		}
	}
	if err := controller.SelectDocument("a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.SetSidebar(app.SidebarSourceControl); err != nil {
		t.Fatal(err)
	}
	wantWindow := app.WindowState{X: 40, Y: 50, Width: 1024, Height: 720, Maximized: true}
	if err := controller.UpdateWindowState(wantWindow); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenProject(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	if got := controller.Snapshot(); got.Sidebar != app.SidebarExplorer || len(got.Documents) != 0 {
		t.Fatalf("first opening of second Project retained prior state: %+v", got)
	}

	restarted := app.NewControllerWithStateDir(stateDir)
	if err := restarted.OpenProject(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	state := restarted.Snapshot()
	if len(state.Documents) != 2 || state.Documents[0].Path != "a.txt" || state.Documents[1].Path != "b.txt" || state.Document.Path != "a.txt" {
		t.Fatalf("restored tabs = %+v, active = %+v", state.Documents, state.Document)
	}
	if state.Sidebar != app.SidebarSourceControl {
		t.Fatalf("restored sidebar = %q", state.Sidebar)
	}
	if state.Window != wantWindow {
		t.Fatalf("restored window = %+v, want %+v", state.Window, wantWindow)
	}
}

func TestCrashRecoveryKeepsUnsavedTextOutsideOriginalFile(t *testing.T) {
	stateDir := t.TempDir()
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved 中文 🚀"); err != nil {
		t.Fatal(err)
	}

	restarted := app.NewControllerWithStateDir(stateDir)
	if err := restarted.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "original" {
		t.Fatalf("recovery silently overwrote original: %q", contents)
	}
	state := restarted.Snapshot()
	if state.Document.Text != "original" || state.Document.Dirty {
		t.Fatalf("restarted document = %+v, want clean disk contents", state.Document)
	}
	if len(state.Recoveries) != 1 {
		t.Fatalf("recoveries = %+v, want one", state.Recoveries)
	}
	recovery := state.Recoveries[0]
	if recovery.Path != "note.txt" || recovery.OriginalText != "original" || recovery.RecoveredText != "unsaved 中文 🚀" {
		t.Fatalf("recovery comparison = %+v", recovery)
	}
}

func TestRecoveryCanBeRestoredToEditorWithoutOverwritingOriginal(t *testing.T) {
	stateDir := t.TempDir()
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("recovered draft"); err != nil {
		t.Fatal(err)
	}
	restarted := app.NewControllerWithStateDir(stateDir)
	if err := restarted.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	if err := restarted.RestoreRecovery("note.txt"); err != nil {
		t.Fatalf("restore recovery: %v", err)
	}
	state := restarted.Snapshot()
	if state.Document.Text != "recovered draft" || !state.Document.Dirty || len(state.Recoveries) != 0 {
		t.Fatalf("restored state = %+v, recoveries = %+v", state.Document, state.Recoveries)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "original" {
		t.Fatalf("Restore Recovery wrote the original before Save: %q", contents)
	}
	if err := restarted.SaveDocument(context.Background()); err != nil {
		t.Fatal(err)
	}
	contents, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "recovered draft" {
		t.Fatalf("manual Save after recovery = %q", contents)
	}
}

func TestRecoveryCanBeExplicitlyDiscarded(t *testing.T) {
	stateDir := t.TempDir()
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unwanted draft"); err != nil {
		t.Fatal(err)
	}
	restarted := app.NewControllerWithStateDir(stateDir)
	if err := restarted.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	if err := restarted.DiscardRecovery("note.txt"); err != nil {
		t.Fatalf("discard recovery: %v", err)
	}
	if got := restarted.Snapshot(); len(got.Recoveries) != 0 || got.Document.Text != "original" || got.Document.Dirty {
		t.Fatalf("discard changed the original document or retained recovery: %+v", got)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "original" {
		t.Fatalf("Discard Recovery wrote original: %q", contents)
	}
	restarted = app.NewControllerWithStateDir(stateDir)
	if err := restarted.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if len(restarted.Snapshot().Recoveries) != 0 {
		t.Fatal("discarded recovery returned after restart")
	}
}

func TestConfirmedDiscardCloseDoesNotLeaveRecovery(t *testing.T) {
	stateDir := t.TempDir()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(stateDir)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("discard me"); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.RequestCloseDocument("note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.ResolveClose(app.CloseDiscard); err != nil {
		t.Fatal(err)
	}

	restarted := app.NewControllerWithStateDir(stateDir)
	if err := restarted.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if len(restarted.Snapshot().Recoveries) != 0 {
		t.Fatal("explicit Don't Save left crash recovery behind")
	}
}
