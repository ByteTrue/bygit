package app_test

import (
	"context"
	"fmt"
	"reflect"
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

func TestHistoryGraphAssignsStableLanesEdgesAndReferencesForRealMerge(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "base.txt", "base\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")
	base := strings.TrimSpace(git(t, root, "rev-parse", "HEAD"))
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
	state := controller.Snapshot()
	graph := state.HistoryGraph
	if graph == nil || graph.LaneCount != 2 || len(graph.Rows) != len(state.History) {
		t.Fatalf("history graph = %+v, history = %+v", graph, state.History)
	}
	rows := make(map[string]app.HistoryGraphRow, len(graph.Rows))
	for _, row := range graph.Rows {
		rows[row.Commit] = row
	}
	mergeRow, ok := rows[merge]
	if !ok || mergeRow.Lane != 0 || len(mergeRow.Edges) != 2 {
		t.Fatalf("merge graph row = %+v", mergeRow)
	}
	if mergeRow.Edges[0].Parent != mainCommit || mergeRow.Edges[0].Merge {
		t.Fatalf("first parent edge = %+v", mergeRow.Edges[0])
	}
	if mergeRow.Edges[1].Parent != feature || !mergeRow.Edges[1].Merge || mergeRow.Edges[1].ToLane == mergeRow.Lane {
		t.Fatalf("second parent edge = %+v", mergeRow.Edges[1])
	}
	featureRow := rows[feature]
	if featureRow.Lane != mergeRow.Edges[1].ToLane {
		t.Fatalf("feature lane = %d, merge edge = %+v", featureRow.Lane, mergeRow.Edges[1])
	}
	if len(featureRow.Edges) != 1 || featureRow.Edges[0].Parent != base {
		t.Fatalf("feature parent edge = %+v", featureRow.Edges)
	}
	mainRow := rows[mainCommit]
	if len(mainRow.Edges) != 1 || mainRow.Edges[0].Parent != base {
		t.Fatalf("main parent edge = %+v", mainRow.Edges)
	}
	if featureRow.Edges[0].ToLane != mainRow.Edges[0].ToLane {
		t.Fatalf("branches do not converge on base: feature %+v main %+v", featureRow.Edges[0], mainRow.Edges[0])
	}
	baseRow := rows[base]
	if baseRow.Lane != mainRow.Edges[0].ToLane || baseRow.Prefix == "" {
		t.Fatalf("base graph row = %+v", baseRow)
	}
	for _, row := range graph.Rows {
		if !strings.Contains(row.Prefix, "*") {
			t.Errorf("row %s has no commit node: %q", row.Commit, row.Prefix)
		}
	}
	if !slices.Contains(mergeRow.References, main) || !slices.Contains(featureRow.References, "feature") {
		t.Fatalf("graph references lost: merge %v feature %v", mergeRow.References, featureRow.References)
	}
	if !strings.Contains(mergeRow.Prefix, "\\") {
		t.Fatalf("merge row does not show a branch edge: %q", mergeRow.Prefix)
	}

	if err := controller.SelectHistoryCommit(feature); err != nil {
		t.Fatal(err)
	}
	if state := controller.Snapshot(); state.HistorySelection != feature {
		t.Fatalf("selected history = %q", state.HistorySelection)
	}
	if err := controller.ShowProjectHistory(context.Background()); err != nil {
		t.Fatal(err)
	}
	refreshed := controller.Snapshot()
	if refreshed.HistorySelection != feature {
		t.Fatalf("selection did not survive refresh: %q", refreshed.HistorySelection)
	}
	if !reflect.DeepEqual(refreshed.HistoryGraph, graph) {
		t.Fatalf("graph changed after refresh: %+v -> %+v", graph, refreshed.HistoryGraph)
	}
	if err := controller.SelectHistoryCommit(strings.Repeat("0", 40)); err == nil {
		t.Fatal("selecting a commit outside history unexpectedly succeeded")
	}
	if err := controller.SelectHistoryCommit("not-a-commit"); err == nil {
		t.Fatal("selecting a malformed commit unexpectedly succeeded")
	}
}

func TestHistoryGraphRendersDeterministicMergeAndConvergenceLanes(t *testing.T) {
	commits := []app.HistoryCommit{
		{Hash: "merge", Parents: []string{"main", "feature"}},
		{Hash: "main", Parents: []string{"base"}},
		{Hash: "feature", Parents: []string{"base"}},
		{Hash: "base"},
	}
	graph := app.BuildHistoryGraph(commits)
	if graph == nil || graph.LaneCount != 2 || len(graph.Rows) != 4 {
		t.Fatalf("graph = %+v", graph)
	}
	want := []struct {
		lane   int
		prefix string
		edges  []app.HistoryGraphEdge
	}{
		{0, "* \\", []app.HistoryGraphEdge{{Parent: "main", FromLane: 0, ToLane: 0}, {Parent: "feature", FromLane: 0, ToLane: 1, Merge: true}}},
		{0, "* |", []app.HistoryGraphEdge{{Parent: "base", FromLane: 0, ToLane: 0}}},
		{1, "| *", []app.HistoryGraphEdge{{Parent: "base", FromLane: 1, ToLane: 0}}},
		{0, "*", nil},
	}
	for i, row := range graph.Rows {
		if row.Lane != want[i].lane {
			t.Errorf("row %d lane = %d, want %d", i, row.Lane, want[i].lane)
		}
		if row.Prefix != want[i].prefix {
			t.Errorf("row %d prefix = %q, want %q", i, row.Prefix, want[i].prefix)
		}
		if !slices.Equal(row.Edges, want[i].edges) {
			t.Errorf("row %d edges = %+v, want %+v", i, row.Edges, want[i].edges)
		}
	}
}

func TestHistoryGraphHandlesLongLinearHistoryWithoutLaneGrowth(t *testing.T) {
	const count = 5000
	commits := make([]app.HistoryCommit, count)
	for i := range commits {
		commits[i].Hash = fmt.Sprintf("%040d", i)
		if i+1 < count {
			commits[i].Parents = []string{fmt.Sprintf("%040d", i+1)}
		}
	}
	graph := app.BuildHistoryGraph(commits)
	if graph == nil || graph.LaneCount != 1 || len(graph.Rows) != count {
		t.Fatalf("long history graph = lanes %v rows %v", graph.LaneCount, len(graph.Rows))
	}
	for i, row := range graph.Rows {
		if row.Lane != 0 || row.Prefix != "*" || len(row.Edges) > 1 {
			t.Fatalf("row %d = %+v", i, row)
		}
	}
}
