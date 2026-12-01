package app

import "strings"

// HistoryGraph is the lane layout of one ordered commit history slice.
//
// Rows follow the history's newest-first order. Each edge connects a commit
// node to one of its parents, so a second or later edge is a merge.
type HistoryGraph struct {
	LaneCount int
	Rows      []HistoryGraphRow
}

// HistoryGraphRow is one commit's position and lane art in a history graph.
type HistoryGraphRow struct {
	Commit     string
	Lane       int
	Prefix     string
	References []string
	Edges      []HistoryGraphEdge
}

// HistoryGraphEdge is a commit-to-parent lane connection.
type HistoryGraphEdge struct {
	Parent   string
	FromLane int
	ToLane   int
	Merge    bool
}

// BuildHistoryGraph assigns stable lanes to commits and their parent edges.
//
// A commit keeps the lane reserved by its first child while that branch is
// active. Merges open lanes for their additional parents, and branches
// converge when they reach a shared parent. The Prefix uses '*' for a commit
// node, '|' for a continuing lane, '\\' for a branch opening, and '/' for a
// branch converging from the right.
func BuildHistoryGraph(commits []HistoryCommit) *HistoryGraph {
	graph := &HistoryGraph{Rows: make([]HistoryGraphRow, 0, len(commits))}
	lanes := make([]string, 0)
	for _, commit := range commits {
		before := append([]string(nil), lanes...)
		matches := make([]int, 0, 1)
		for lane, expected := range lanes {
			if expected == commit.Hash {
				matches = append(matches, lane)
			}
		}
		nodeLane := -1
		if len(matches) > 0 {
			nodeLane = matches[0]
		} else {
			nodeLane = firstEmptyLane(lanes)
			lanes = growLanes(lanes, nodeLane+1)
		}
		for _, lane := range matches {
			lanes[lane] = ""
		}

		row := HistoryGraphRow{
			Commit:     commit.Hash,
			Lane:       nodeLane,
			References: append([]string(nil), commit.References...),
			Edges:      make([]HistoryGraphEdge, 0, len(commit.Parents)),
		}
		for parentIndex, parent := range commit.Parents {
			if parent == "" {
				continue
			}
			target := existingLane(lanes, parent)
			if target < 0 {
				if parentIndex == 0 {
					target = nodeLane
				} else {
					target = firstEmptyLane(lanes)
				}
				lanes = growLanes(lanes, target+1)
			}
			lanes[target] = parent
			row.Edges = append(row.Edges, HistoryGraphEdge{
				Parent:   parent,
				FromLane: nodeLane,
				ToLane:   target,
				Merge:    parentIndex > 0,
			})
		}
		after := append([]string(nil), lanes...)
		for len(lanes) > 0 && lanes[len(lanes)-1] == "" {
			lanes = lanes[:len(lanes)-1]
		}
		row.Prefix = historyLanePrefix(before, after, commit.Hash, nodeLane)
		if width := max(len(before), len(after)); width > graph.LaneCount {
			graph.LaneCount = width
		}
		graph.Rows = append(graph.Rows, row)
	}
	return graph
}

func firstEmptyLane(lanes []string) int {
	for lane, expected := range lanes {
		if expected == "" {
			return lane
		}
	}
	return len(lanes)
}

func existingLane(lanes []string, commit string) int {
	for lane, expected := range lanes {
		if expected == commit {
			return lane
		}
	}
	return -1
}

func growLanes(lanes []string, size int) []string {
	for len(lanes) < size {
		lanes = append(lanes, "")
	}
	return lanes
}

func historyLanePrefix(before, after []string, commit string, nodeLane int) string {
	width := max(len(before), len(after))
	lanes := make([]string, width)
	for lane := range lanes {
		lanes[lane] = " "
	}
	for lane, expected := range before {
		if expected != "" {
			lanes[lane] = "|"
		}
	}
	for lane, expected := range before {
		if lane == nodeLane || expected != commit {
			continue
		}
		if lane > nodeLane {
			lanes[lane] = "/"
		} else {
			lanes[lane] = "\\"
		}
	}
	for lane, expected := range after {
		if lane == nodeLane || expected == "" {
			continue
		}
		if lane < len(before) && before[lane] != "" {
			continue
		}
		if lane > nodeLane {
			lanes[lane] = "\\"
		} else {
			lanes[lane] = "/"
		}
	}
	lanes[nodeLane] = "*"
	return strings.TrimRight(strings.Join(lanes, " "), " ")
}
