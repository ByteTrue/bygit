package desktop

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

type historyGraphRepo struct {
	root, main, base, feature, mainCommit, merge string
}

func newHistoryGraphRepo(t *testing.T) historyGraphRepo {
	t.Helper()
	repo := historyGraphRepo{root: t.TempDir()}
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		desktopGit(t, repo.root, args...)
	}
	if err := os.WriteFile(filepath.Join(repo.root, "base.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, repo.root, "add", ".")
	desktopGit(t, repo.root, "commit", "-m", "base")
	repo.base = strings.TrimSpace(desktopGit(t, repo.root, "rev-parse", "HEAD"))
	repo.main = strings.TrimSpace(desktopGit(t, repo.root, "branch", "--show-current"))
	desktopGit(t, repo.root, "checkout", "-b", "feature")
	if err := os.WriteFile(filepath.Join(repo.root, "feature.txt"), []byte("feature\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, repo.root, "add", ".")
	desktopGit(t, repo.root, "commit", "-m", "feature work")
	repo.feature = strings.TrimSpace(desktopGit(t, repo.root, "rev-parse", "HEAD"))
	desktopGit(t, repo.root, "checkout", repo.main)
	if err := os.WriteFile(filepath.Join(repo.root, "main.txt"), []byte("main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, repo.root, "add", ".")
	desktopGit(t, repo.root, "commit", "-m", "main work")
	repo.mainCommit = strings.TrimSpace(desktopGit(t, repo.root, "rev-parse", "HEAD"))
	desktopGit(t, repo.root, "merge", "--no-ff", "-m", "merge feature", "feature")
	repo.merge = strings.TrimSpace(desktopGit(t, repo.root, "rev-parse", "HEAD"))
	return repo
}

func TestHistoryGraphRendersLanesReferencesSelectionAndScroll(t *testing.T) {
	repo := newHistoryGraphRepo(t)
	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), repo.root); err != nil {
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
	state := controller.Snapshot()
	graph := state.HistoryGraph
	if graph == nil || graph.LaneCount != 2 || len(graph.Rows) != 4 {
		t.Fatalf("UI history graph = %+v", graph)
	}
	tt.Frame()
	if !slices.Contains(tt.Texts(), "Commit Graph") {
		t.Fatalf("graph header is not rendered: %v", tt.Texts())
	}
	for _, row := range graph.Rows {
		if !slices.Contains(tt.Texts(), row.Prefix) {
			t.Fatalf("graph row %q is not rendered: %v", row.Prefix, tt.Texts())
		}
	}
	if !tt.HasText("Refs: "+repo.main) || !tt.HasText("Refs: feature") {
		t.Fatalf("graph reference labels are not rendered: %v", tt.Texts())
	}
	if err := tt.Click("merge feature"); err != nil {
		t.Fatalf("selectable graph commit missing: %v", tt.Texts())
	}
	if got := controller.Snapshot().HistorySelection; got != repo.merge {
		t.Fatalf("selected graph commit = %q, want %s", got, repo.merge)
	}
	tt.Frame()
	if !slices.Contains(tt.Texts(), "● merge feature") {
		t.Fatalf("selected graph commit is not marked: %v", tt.Texts())
	}

	shell.historyScroll.Y = 40
	tt.Frame()
	scrolled := shell.historyScroll.Y
	if scrolled == 0 {
		t.Fatal("history scroll did not move; long history would be hard to browse")
	}
	if err := tt.Click("History"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := controller.Snapshot().HistorySelection; got != repo.merge {
		t.Fatalf("selection after refresh = %q, want %s", got, repo.merge)
	}
	if got := shell.historyScroll.Y; got != scrolled {
		t.Fatalf("history scroll after refresh = %v, want %v", got, scrolled)
	}
}

func TestLongHistoryLoadIsDispatchedWithoutBlockingTheUI(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init", "-b", "main"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		desktopGit(t, root, args...)
	}
	importLinearHistory(t, root, 5000)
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

	gate := make(chan struct{})
	started := make(chan struct{})
	shell.run = func(fn func()) {
		go func() {
			close(started)
			<-gate
			fn()
		}()
	}
	if err := tt.Click("History"); err != nil {
		t.Fatalf("History control missing: %v", tt.Texts())
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("history load was not dispatched")
	}
	if history := controller.Snapshot().History; history != nil {
		t.Fatalf("history load blocked the UI thread: %+v", history)
	}
	close(gate)
	waitDesktopState(t, controller, func(state app.State) bool { return len(state.History) == 5000 })
	state := controller.Snapshot()
	if state.HistoryGraph == nil || len(state.HistoryGraph.Rows) != 5000 || state.HistoryGraph.LaneCount != 1 {
		t.Fatalf("long history graph rows = %d, graph = %+v", len(state.History), state.HistoryGraph)
	}
	tt.Frame()
	if !slices.Contains(tt.Texts(), "Commit Graph") {
		t.Fatalf("long history graph is not rendered: %v", tt.Texts())
	}
}

func importLinearHistory(t *testing.T, root string, commits int) {
	t.Helper()
	var stream bytes.Buffer
	stream.WriteString("blob\nmark :1\ndata 5\nbase\n\n")
	const baseTime int64 = 1700000000
	firstSubject := "base"
	fmt.Fprintf(&stream, "commit refs/heads/main\nmark :2\nauthor bygit tests <tests@example.invalid> %d +0000\ncommitter bygit tests <tests@example.invalid> %d +0000\ndata %d\n%s\nM 100644 :1 base.txt\n\n", baseTime, baseTime, len(firstSubject), firstSubject)
	for i := 1; i < commits; i++ {
		subject := fmt.Sprintf("commit %d", i)
		stamp := baseTime + int64(i)
		fmt.Fprintf(&stream, "commit refs/heads/main\nmark :%d\nauthor bygit tests <tests@example.invalid> %d +0000\ncommitter bygit tests <tests@example.invalid> %d +0000\ndata %d\n%s\nfrom :%d\n\n", i+2, stamp, stamp, len(subject), subject, i+1)
	}
	cmd := exec.Command("git", "fast-import", "--quiet")
	cmd.Dir = root
	cmd.Stdin = &stream
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git fast-import: %v: %s", err, output)
	}
	desktopGit(t, root, "reset", "--hard", "main")
}

func TestLargeMultiDiffLoadIsDispatchedWithoutBlockingTheUI(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "bygit tests"}, {"config", "user.email", "tests@example.invalid"}} {
		desktopGit(t, root, args...)
	}
	const files = 100
	for i := 0; i < files; i++ {
		name := fmt.Sprintf("file-%03d.txt", i)
		if err := os.WriteFile(filepath.Join(root, name), []byte("base\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	desktopGit(t, root, "add", ".")
	desktopGit(t, root, "commit", "-m", "base")
	for i := 0; i < files; i++ {
		name := fmt.Sprintf("file-%03d.txt", i)
		if err := os.WriteFile(filepath.Join(root, name), []byte("base\nchanged\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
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
	waitDesktopState(t, controller, func(state app.State) bool { return !state.Loading && len(state.Changes) == files })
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
	if err := tt.Click("Multi-Diff"); err != nil {
		t.Fatalf("Multi-Diff control missing: %v", tt.Texts())
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("multi-diff load was not dispatched")
	}
	if multiDiff := controller.Snapshot().MultiDiff; multiDiff != nil {
		t.Fatalf("multi-diff load blocked the UI thread: %+v", multiDiff)
	}
	close(gate)
	waitDesktopState(t, controller, func(state app.State) bool { return state.MultiDiff != nil && len(state.MultiDiff.Files) == files })
	tt.Frame()
	if !tt.HasText(fmt.Sprintf("Multi-Diff · %d files", files)) {
		t.Fatalf("large multi-diff is not rendered: %v", tt.Texts())
	}
}
