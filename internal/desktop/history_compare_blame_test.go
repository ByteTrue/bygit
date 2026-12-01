package desktop

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func newDesktopCompareRepo(t *testing.T) (root, base, feature string) {
	t.Helper()
	root = t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "Alice"}, {"config", "user.email", "alice@example.invalid"}} {
		desktopGit(t, root, args...)
	}
	if err := os.WriteFile(filepath.Join(root, "shared.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", ".")
	desktopGit(t, root, "commit", "-m", "base")
	base = strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	desktopGit(t, root, "update-ref", "refs/remotes/origin/main", base)
	desktopGit(t, root, "checkout", "-b", "feature")
	if err := os.WriteFile(filepath.Join(root, "feature.txt"), []byte("feature\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", ".")
	desktopGit(t, root, "commit", "-m", "feature change")
	feature = strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	return root, base, feature
}

func newDesktopInlineBlameRepo(t *testing.T) (root, base, changed string) {
	t.Helper()
	root = t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "Alice"}, {"config", "user.email", "alice@example.invalid"}} {
		desktopGit(t, root, args...)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("first\nsecond\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	base = strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	desktopGit(t, root, "config", "user.name", "Bob")
	desktopGit(t, root, "config", "user.email", "bob@example.invalid")
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("first\nchanged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "commit", "-am", "change second")
	changed = strings.TrimSpace(desktopGit(t, root, "rev-parse", "HEAD"))
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("first\nchanged\nworking\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, base, changed
}

func TestHistoryCompareWithBranchAndMergeBaseRendersReadOnlyDiff(t *testing.T) {
	root, base, feature := newDesktopCompareRepo(t)
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1500, 1000)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.IsRepository })
	tt.Frame()
	if err := tt.Click("History"); err != nil {
		t.Fatalf("History control missing: %v", tt.Texts())
	}
	waitDesktopState(t, controller, func(state app.State) bool { return len(state.History) == 2 })
	tt.Frame()
	if err := tt.Click("feature change"); err != nil {
		t.Fatalf("history selection control missing: %v", tt.Texts())
	}
	if state := controller.Snapshot(); state.HistorySelection != feature {
		t.Fatalf("history selection = %q, want %q", state.HistorySelection, feature)
	}
	tt.Frame()
	if err := tt.Click("Compare with"); err != nil {
		t.Fatalf("compare ref input missing: %v", tt.Texts())
	}
	tt.Type("main")
	tt.Frame()
	if err := tt.Click("Compare"); err != nil {
		t.Fatalf("compare control missing: %v", tt.Texts())
	}
	state := waitDesktopState(t, controller, func(state app.State) bool {
		return state.CommitDiff != nil && state.CommitDiff.BaseLabel == "main"
	})
	if state.CommitDiff.Base != base || state.CommitDiff.Commit != feature {
		t.Fatalf("compare bases = %+v", state.CommitDiff)
	}
	tt.Frame()
	header := "Compare " + shortRevision(feature) + " with main · base " + shortRevision(base)
	if !tt.HasText(header) {
		t.Fatalf("comparison header %q is missing: %v", header, tt.Texts())
	}
	if !tt.HasText("feature.txt · added") {
		t.Fatalf("comparison file list is missing: %v", tt.Texts())
	}
	if len(state.CommitDiff.Files) != 1 || state.CommitDiff.Files[0].Diff == nil || state.CommitDiff.Files[0].Diff.Editable {
		t.Fatalf("comparison rendered an editable diff: %+v", state.CommitDiff.Files)
	}
	if err := tt.Click("Inline"); err != nil {
		t.Fatalf("inline layout control missing: %v", tt.Texts())
	}
	waitDesktopState(t, controller, func(state app.State) bool {
		return state.CommitDiff != nil && state.CommitDiff.Files[0].Diff.Layout == app.Inline
	})
	tt.Frame()
	if !tt.HasText("feature.txt · added") {
		t.Fatalf("inline comparison lost the file list: %v", tt.Texts())
	}
	if err := tt.Click("Split"); err != nil {
		t.Fatalf("split layout control missing: %v", tt.Texts())
	}
	waitDesktopState(t, controller, func(state app.State) bool {
		return state.CommitDiff != nil && state.CommitDiff.Files[0].Diff.Layout == app.Split
	})

	if err := tt.Click("Merge Base"); err != nil {
		t.Fatalf("merge base control missing: %v", tt.Texts())
	}
	state = waitDesktopState(t, controller, func(state app.State) bool {
		return state.CommitDiff != nil && state.CommitDiff.MergeBase
	})
	if state.CommitDiff.Base != base || len(state.CommitDiff.Files) != 1 || state.CommitDiff.Files[0].Path != "feature.txt" {
		t.Fatalf("merge-base comparison = %+v", state.CommitDiff)
	}
	tt.Frame()
	header = "Compare " + shortRevision(feature) + " with merge base of main · base " + shortRevision(base)
	if !tt.HasText(header) {
		t.Fatalf("merge-base header %q is missing: %v", header, tt.Texts())
	}
}

func TestHistoryCompareLoadIsDispatchedWithoutBlockingTheUI(t *testing.T) {
	root, _, feature := newDesktopCompareRepo(t)
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.IsRepository })
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1500, 1000)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("History"); err != nil {
		t.Fatalf("History control missing: %v", tt.Texts())
	}
	waitDesktopState(t, controller, func(state app.State) bool { return len(state.History) == 2 })
	tt.Frame()
	if err := tt.Click("feature change"); err != nil {
		t.Fatalf("history selection control missing: %v", tt.Texts())
	}
	if err := tt.Click("Compare with"); err != nil {
		t.Fatalf("compare ref input missing: %v", tt.Texts())
	}
	tt.Type("main")
	tt.Frame()

	gate := make(chan struct{})
	started := make(chan struct{})
	shell.run = func(fn func()) {
		go func() {
			close(started)
			<-gate
			fn()
		}()
	}
	if err := tt.Click("Compare"); err != nil {
		t.Fatalf("compare control missing: %v", tt.Texts())
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("comparison was not dispatched")
	}
	if diff := controller.Snapshot().CommitDiff; diff != nil {
		t.Fatalf("comparison blocked the UI thread: %+v", diff)
	}
	tt.Frame()
	close(gate)
	shell.run = func(fn func()) { fn() }
	state := waitDesktopState(t, controller, func(state app.State) bool {
		return state.CommitDiff != nil && state.CommitDiff.BaseLabel == "main"
	})
	if state.CommitDiff.Commit != feature {
		t.Fatalf("dispatched comparison = %+v", state.CommitDiff)
	}
	tt.Frame()
	if !tt.HasText("feature.txt · added") {
		t.Fatalf("dispatched comparison did not render: %v", tt.Texts())
	}

	if err := tt.Click("Compare with"); err != nil {
		t.Fatalf("compare ref input missing: %v", tt.Texts())
	}
	tt.Type("missing-ref")
	tt.Frame()
	if err := tt.Click("Compare"); err != nil {
		t.Fatalf("compare control missing: %v", tt.Texts())
	}
	state = waitDesktopState(t, controller, func(state app.State) bool {
		return state.Notification != nil && state.Notification.Summary == "Could not compare commits"
	})
	if !strings.Contains(state.Notification.Detail, "missing-ref") {
		t.Fatalf("comparison diagnostic lost the ref: %+v", state.Notification)
	}
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading })
	if notification := controller.Snapshot().Notification; notification == nil || notification.Summary != "Could not compare commits" {
		t.Fatalf("comparison diagnostic was cleared by a status refresh: %+v", notification)
	}
	tt.Frame()
	if !tt.HasText("Could not compare commits") {
		t.Fatalf("comparison diagnostic did not render: %v", tt.Texts())
	}
}

func TestInlineBlameDecorationStatusBarAndHistoryJump(t *testing.T) {
	root, base, changed := newDesktopInlineBlameRepo(t)
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.IsRepository })
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1500, 1000)
	tt.Frame()
	if err := tt.Click("Inline Blame"); err != nil {
		t.Fatalf("inline blame toggle missing: %v", tt.Texts())
	}
	waitDesktopState(t, controller, func(state app.State) bool {
		return state.InlineBlame != nil && len(state.InlineBlame.Lines) == 3
	})
	tt.Frame()
	if !tt.HasText("Hide Blame") {
		t.Fatalf("inline blame did not become closable: %v", tt.Texts())
	}
	if !tt.HasText("Alice · base · " + shortRevision(base)) {
		t.Fatalf("status bar lost the first line attribution: %v", tt.Texts())
	}

	shell.editor.GoTo(editor.Pos{Line: 1})
	tt.Frame()
	if !tt.HasText("Bob · change second · " + shortRevision(changed)) {
		t.Fatalf("status bar did not follow the caret: %v", tt.Texts())
	}
	if err := tt.Click("Back to History"); err != nil {
		t.Fatalf("history jump control missing: %v", tt.Texts())
	}
	state := waitDesktopState(t, controller, func(state app.State) bool {
		return state.Sidebar == app.SidebarSourceControl && state.HistorySelection != ""
	})
	if state.HistorySelection != changed {
		t.Fatalf("history jump selected %q, want %q", state.HistorySelection, changed)
	}
	tt.Frame()
	if !tt.HasText("Selected " + shortRevision(changed)) {
		t.Fatalf("commit graph did not show the jumped-to commit: %v", tt.Texts())
	}

	if err := controller.SetSidebar(app.SidebarExplorer); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	shell.editor.GoTo(editor.Pos{Line: 0})
	tt.Frame()
	if err := tt.Click("Back to History"); err != nil {
		t.Fatalf("history jump control missing for the first line: %v", err)
	}
	state = waitDesktopState(t, controller, func(state app.State) bool { return state.HistorySelection == base })
	if state.HistorySelection != base {
		t.Fatalf("first-line history jump selected %q", state.HistorySelection)
	}

	if err := controller.SetSidebar(app.SidebarExplorer); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Hide Blame"); err != nil {
		t.Fatalf("inline blame close control missing: %v", tt.Texts())
	}
	if state := controller.Snapshot(); state.InlineBlame != nil {
		t.Fatalf("inline blame was not closed: %+v", state.InlineBlame)
	}
	tt.Frame()
	if !tt.HasText("Inline Blame") || tt.HasText("Back to History") {
		t.Fatalf("closed inline blame left controls behind: %v", tt.Texts())
	}
}

func TestInlineBlameLoadIsDispatchedWithoutBlockingTheUI(t *testing.T) {
	root, _, _ := newDesktopInlineBlameRepo(t)
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	controller.RefreshSourceControl()
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && state.IsRepository })
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1500, 1000)
	tt.Frame()

	gate := make(chan struct{})
	started := make(chan struct{})
	shell.run = func(fn func()) {
		go func() {
			close(started)
			<-gate
			fn()
		}()
	}
	if err := tt.Click("Inline Blame"); err != nil {
		t.Fatalf("inline blame toggle missing: %v", tt.Texts())
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("inline blame load was not dispatched")
	}
	if blame := controller.Snapshot().InlineBlame; blame != nil {
		t.Fatalf("inline blame load blocked the UI thread: %+v", blame)
	}
	tt.Frame()
	close(gate)
	waitDesktopState(t, controller, func(state app.State) bool {
		return state.InlineBlame != nil && len(state.InlineBlame.Lines) == 3
	})
	tt.Frame()
	if !tt.HasText("Hide Blame") {
		t.Fatalf("dispatched inline blame did not render: %v", tt.Texts())
	}
}

func TestInlineBlameInlaysFollowLinesAndIgnoreStaleText(t *testing.T) {
	buffer := editor.NewBuffer("first\nchanged\nworking\n")
	blame := &app.BlameView{Path: "note.txt", Lines: []app.BlameLine{
		{Commit: strings.Repeat("a", 40), Line: 1, Author: "Alice", Text: "first"},
		{Commit: strings.Repeat("b", 40), Line: 2, Author: "Bob", Text: "changed"},
		{Line: 3, NotCommitted: true, Text: "working"},
	}}
	inlays := inlineBlameInlays(buffer, blame, 0, 10)
	if len(inlays) != 3 {
		t.Fatalf("inlays = %+v, want three attributed lines", inlays)
	}
	wantOffsets := []int{len("first"), len("first\nchanged"), len("first\nchanged\nworking")}
	wantTexts := []string{"  Alice · aaaaaaa", "  Bob · bbbbbbb", "  Working tree · not committed"}
	for i, inlay := range inlays {
		if inlay.Offset != wantOffsets[i] || inlay.Text != wantTexts[i] || !inlay.Trailing {
			t.Errorf("inlay %d = %+v, want offset %d text %q trailing", i, inlay, wantOffsets[i], wantTexts[i])
		}
	}
	visible := inlineBlameInlays(buffer, blame, 1, 1)
	if len(visible) != 1 || visible[0].Offset != wantOffsets[1] {
		t.Fatalf("visible-range inlays = %+v, want only the second line", visible)
	}
	buffer.Edit(editor.Edit{Start: len("first\n"), End: len("first\nchanged"), Text: "modified"})
	if stale := inlineBlameInlays(buffer, blame, 1, 1); len(stale) != 0 {
		t.Fatalf("stale blame still decorated the edited line: %+v", stale)
	}

	var large strings.Builder
	largeBlame := &app.BlameView{Path: "large.txt", Lines: make([]app.BlameLine, 5000)}
	for i := range largeBlame.Lines {
		text := "line " + strconv.Itoa(i)
		large.WriteString(text + "\n")
		largeBlame.Lines[i] = app.BlameLine{Commit: strings.Repeat("c", 40), Line: i + 1, Author: "Alice", Text: text}
	}
	largeBuffer := editor.NewBuffer(large.String())
	ranged := inlineBlameInlays(largeBuffer, largeBlame, 100, 120)
	if len(ranged) != 21 {
		t.Fatalf("large-file visible-range inlays = %d, want 21", len(ranged))
	}
}
