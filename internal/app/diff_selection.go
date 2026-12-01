package app

import (
	"bytes"
	"context"
	"fmt"
	"os"
)

// DiffLineSide selects the old or new side of a diff for a line range.
type DiffLineSide uint8

const (
	OldLines DiffLineSide = iota
	NewLines
)

func (side DiffLineSide) String() string {
	if side == OldLines {
		return "old"
	}
	if side == NewLines {
		return "new"
	}
	return fmt.Sprintf("side(%d)", side)
}

// LineSelection is an inclusive, 1-based range on one side of the loaded diff.
type LineSelection struct {
	Side       DiffLineSide
	Start, End int
}

// DiffSelection names either one whole hunk (0-based index) or a line range.
// When Lines is non-nil the hunk index is ignored; the range is resolved against
// the loaded DiffView exactly as the Review UI displayed it.
type DiffSelection struct {
	Hunk  int
	Lines *LineSelection
}

func (selection DiffSelection) describe() string {
	if selection.Lines != nil {
		return fmt.Sprintf("%s lines %d-%d", selection.Lines.Side, selection.Lines.Start, selection.Lines.End)
	}
	return fmt.Sprintf("hunk %d", selection.Hunk+1)
}

type diffOperation uint8

const (
	stageDiffOperation diffOperation = iota
	unstageDiffOperation
	discardDiffOperation
)

func (operation diffOperation) name() string {
	switch operation {
	case stageDiffOperation:
		return "stage"
	case unstageDiffOperation:
		return "unstage"
	case discardDiffOperation:
		return "discard"
	}
	return "change"
}

type diffExpectation struct {
	snapshot         string
	ignoreWhitespace bool
	contextLines     int
}

type diffUnit struct {
	first, last int
	hasOld      bool
	hasNew      bool
}

func splitDiffUnits(hunk DiffHunk) []diffUnit {
	var units []diffUnit
	for i := 0; i < len(hunk.Lines); {
		if hunk.Lines[i].Kind == ContextLine {
			i++
			continue
		}
		start := i
		var hasOld, hasNew bool
		for i < len(hunk.Lines) && hunk.Lines[i].Kind != ContextLine {
			if hunk.Lines[i].Kind == DeletedLine {
				hasOld = true
			} else {
				hasNew = true
			}
			i++
		}
		end := i - 1
		if hasOld && hasNew {
			units = append(units, diffUnit{first: start, last: end, hasOld: true, hasNew: true})
			continue
		}
		for j := start; j <= end; j++ {
			units = append(units, diffUnit{first: j, last: j, hasOld: hasOld, hasNew: hasNew})
		}
	}
	return units
}

func unitNumbers(hunk DiffHunk, unit diffUnit, side DiffLineSide) []int {
	var numbers []int
	for i := unit.first; i <= unit.last; i++ {
		line := hunk.Lines[i]
		if side == OldLines && line.Kind == DeletedLine {
			numbers = append(numbers, line.OldNumber)
		}
		if side == NewLines && line.Kind == AddedLine {
			numbers = append(numbers, line.NewNumber)
		}
	}
	return numbers
}

// selectDiffUnits validates a selection against one hunk. A replacement block
// with both deletions and additions is atomic: a range that only covers part of
// it is rejected instead of silently staging half a modified block.
func selectDiffUnits(diff *DiffView, selection DiffSelection) (int, map[int]bool, error) {
	if selection.Hunk < 0 || selection.Hunk >= len(diff.Hunks) {
		return 0, nil, fmt.Errorf("select hunk: %d is outside 1-%d", selection.Hunk+1, len(diff.Hunks))
	}
	hunk := diff.Hunks[selection.Hunk]
	units := splitDiffUnits(hunk)
	selected := make(map[int]bool, len(units))
	if selection.Lines == nil {
		for i := range units {
			selected[i] = true
		}
		return selection.Hunk, selected, nil
	}
	lines := *selection.Lines
	if lines.Side != OldLines && lines.Side != NewLines {
		return 0, nil, fmt.Errorf("select lines: unknown diff side %d", lines.Side)
	}
	if lines.Start < 1 || lines.End < lines.Start {
		return 0, nil, fmt.Errorf("select lines: invalid %s range %d-%d", lines.Side, lines.Start, lines.End)
	}
	for i, unit := range units {
		numbers := unitNumbers(hunk, unit, lines.Side)
		if len(numbers) == 0 {
			continue
		}
		intersects, covers := false, true
		for _, number := range numbers {
			if number >= lines.Start && number <= lines.End {
				intersects = true
			} else {
				covers = false
			}
		}
		if intersects && !covers {
			return 0, nil, fmt.Errorf("select lines: %s splits a modified block; select all of its changed lines", lines.Side)
		}
		if covers {
			selected[i] = true
		}
	}
	if len(selected) == 0 {
		return 0, nil, fmt.Errorf("select lines: %s range %d-%d does not include changed lines", lines.Side, lines.Start, lines.End)
	}
	return selection.Hunk, selected, nil
}

func selectedLineSet(hunk DiffHunk, selected map[int]bool) []bool {
	selectedLines := make([]bool, len(hunk.Lines))
	for i, unit := range splitDiffUnits(hunk) {
		if !selected[i] {
			continue
		}
		for j := unit.first; j <= unit.last; j++ {
			if hunk.Lines[j].Kind != ContextLine {
				selectedLines[j] = true
			}
		}
	}
	return selectedLines
}

func patchHeader(path string, baseMissing bool) string {
	header := "diff --git a/" + path + " b/" + path + "\n"
	if baseMissing {
		return header + "new file mode 100644\n--- /dev/null\n+++ b/" + path + "\n"
	}
	return header + "--- a/" + path + "\n+++ b/" + path + "\n"
}

const noNewlineMarker = "\\ No newline at end of file\n"

func writePatchLine(builder *bytes.Buffer, prefix byte, diff *DiffView, hunkIndex, lineIndex int) {
	line := diff.Hunks[hunkIndex].Lines[lineIndex]
	builder.WriteByte(prefix)
	if hunkIndex < len(diff.rawHunks) && lineIndex < len(diff.rawHunks[hunkIndex]) {
		builder.Write(diff.rawHunks[hunkIndex][lineIndex])
	} else {
		builder.WriteString(line.Text)
	}
	builder.WriteByte('\n')
	if line.NoNewline {
		builder.WriteString(noNewlineMarker)
	}
}

// buildStagePatch applies the selected changed lines to the index. Its old side
// contains every line the current index has in the hunk (context plus all
// deletions), so dropped additions genuinely do not enter the index.
func buildStagePatch(diff *DiffView, hunkIndex int, selected map[int]bool, baseMissing bool) string {
	hunk := diff.Hunks[hunkIndex]
	selectedLines := selectedLineSet(hunk, selected)
	var body bytes.Buffer
	oldCount, newCount := 0, 0
	newStart := hunk.NewStart
	firstNew := true
	for i, line := range hunk.Lines {
		switch line.Kind {
		case ContextLine:
			writePatchLine(&body, ' ', diff, hunkIndex, i)
			oldCount++
			newCount++
			if firstNew {
				newStart = line.NewNumber
				firstNew = false
			}
		case DeletedLine:
			if selectedLines[i] {
				writePatchLine(&body, '-', diff, hunkIndex, i)
			} else {
				writePatchLine(&body, ' ', diff, hunkIndex, i)
			}
			oldCount++
		case AddedLine:
			if !selectedLines[i] {
				continue
			}
			writePatchLine(&body, '+', diff, hunkIndex, i)
			newCount++
			if firstNew {
				newStart = line.NewNumber
				firstNew = false
			}
		}
	}
	var patch bytes.Buffer
	patch.WriteString(patchHeader(diff.Path, baseMissing))
	fmt.Fprintf(&patch, "@@ -%d,%d +%d,%d @@\n", hunk.OldStart, oldCount, newStart, newCount)
	patch.Write(body.Bytes())
	return patch.String()
}

// buildUndoPatch removes selected lines from the current target (index for
// unstage, worktree for discard). Unselected additions stay as context, so the
// patch is contiguous against the target even when only some lines are selected.
func buildUndoPatch(diff *DiffView, hunkIndex int, selected map[int]bool) string {
	hunk := diff.Hunks[hunkIndex]
	selectedLines := selectedLineSet(hunk, selected)
	var body bytes.Buffer
	oldCount, newCount := 0, 0
	oldStart := hunk.NewStart
	firstOld := true
	for i, line := range hunk.Lines {
		switch line.Kind {
		case ContextLine:
			writePatchLine(&body, ' ', diff, hunkIndex, i)
			oldCount++
			newCount++
			if firstOld {
				oldStart = line.NewNumber
				firstOld = false
			}
		case DeletedLine:
			if !selectedLines[i] {
				continue
			}
			writePatchLine(&body, '+', diff, hunkIndex, i)
			newCount++
		case AddedLine:
			if selectedLines[i] {
				writePatchLine(&body, '-', diff, hunkIndex, i)
			} else {
				writePatchLine(&body, ' ', diff, hunkIndex, i)
			}
			oldCount++
			if !selectedLines[i] {
				newCount++
			}
			if firstOld {
				oldStart = line.NewNumber
				firstOld = false
			}
		}
	}
	var patch bytes.Buffer
	patch.WriteString(patchHeader(diff.Path, false))
	fmt.Fprintf(&patch, "@@ -%d,%d +%d,%d @@\n", oldStart, oldCount, hunk.NewStart, newCount)
	patch.Write(body.Bytes())
	return patch.String()
}

func diffStatusName(status ChangeStatus) string {
	switch status {
	case Added:
		return "added"
	case Modified:
		return "modified"
	case Deleted:
		return "deleted"
	case Renamed:
		return "renamed"
	case Copied:
		return "copied"
	case TypeChanged:
		return "type changed"
	case Conflict:
		return "conflict"
	default:
		return "changed"
	}
}

func validateDiffOperation(change Change, operation diffOperation) error {
	switch operation {
	case stageDiffOperation:
		if change.Area != WorkingTree && change.Area != Untracked {
			if change.Area == Conflicts {
				return fmt.Errorf("stage selection: %s is a conflict path; resolve it in the Merge Editor and stage the whole file", change.Path)
			}
			return fmt.Errorf("stage selection: %s is not a working-tree or untracked change", change.Path)
		}
		if change.Status != Modified && change.Status != Added {
			return fmt.Errorf("stage selection: %s is %s; per-hunk staging is unavailable, stage the whole file", change.Path, diffStatusName(change.Status))
		}
	case unstageDiffOperation:
		if change.Area != Staged {
			return fmt.Errorf("unstage selection: %s is not staged", change.Path)
		}
		if change.Status != Modified && change.Status != Added {
			return fmt.Errorf("unstage selection: %s is %s; per-hunk unstaging is unavailable, unstage the whole file", change.Path, diffStatusName(change.Status))
		}
	case discardDiffOperation:
		if change.Area != WorkingTree {
			if change.Area == Untracked {
				return fmt.Errorf("discard selection: %s is untracked; discard the whole file instead", change.Path)
			}
			if change.Area == Conflicts {
				return fmt.Errorf("discard selection: %s is a conflict path; use the Merge Editor instead", change.Path)
			}
			return fmt.Errorf("discard selection: %s is not a working-tree change", change.Path)
		}
		if change.Status != Modified {
			return fmt.Errorf("discard selection: %s is %s; per-hunk discard is unavailable, discard the whole file instead", change.Path, diffStatusName(change.Status))
		}
	}
	return nil
}

func (c *Controller) currentDiffExpectation(change Change, operation diffOperation) (diffExpectation, error) {
	if err := validateDiffOperation(change, operation); err != nil {
		return diffExpectation{}, err
	}
	c.mu.RLock()
	root := c.state.Project.Root
	if c.state.Selected == nil || *c.state.Selected != change {
		c.mu.RUnlock()
		return diffExpectation{}, fmt.Errorf("%s selection: %s is no longer the selected change", operation.name(), change.Path)
	}
	if c.state.Diff == nil || c.state.DiffLoading {
		c.mu.RUnlock()
		return diffExpectation{}, fmt.Errorf("%s selection: the diff for %s is not loaded", operation.name(), change.Path)
	}
	diff := c.state.Diff
	if diff.Path != change.Path || diff.Area != change.Area {
		c.mu.RUnlock()
		return diffExpectation{}, fmt.Errorf("%s selection: the loaded diff is for a different change", operation.name())
	}
	if !diff.Editable || diff.Binary {
		c.mu.RUnlock()
		return diffExpectation{}, fmt.Errorf("%s selection: %s has a binary diff; stage the whole file instead", operation.name(), change.Path)
	}
	expectation := diffExpectation{snapshot: diff.Snapshot, ignoreWhitespace: diff.IgnoreWhitespace, contextLines: diff.ContextLines}
	dirty := c.hasUnsavedLocked(change.Path)
	c.mu.RUnlock()
	if root == "" {
		return diffExpectation{}, fmt.Errorf("%s selection: no Project is open", operation.name())
	}
	if dirty {
		return diffExpectation{}, fmt.Errorf("%s selection: %s has unsaved edits; save or keep editing before changing the index", operation.name(), change.Path)
	}
	if expectation.ignoreWhitespace {
		return diffExpectation{}, fmt.Errorf("%s selection: partial operations are unavailable while Ignore Whitespace is active; show the exact diff first", operation.name())
	}
	return expectation, nil
}

func (c *Controller) executeDiffSelection(ctx context.Context, change Change, selection DiffSelection, operation diffOperation, expectation diffExpectation) error {
	if err := validateDiffOperation(change, operation); err != nil {
		return err
	}
	c.mu.RLock()
	root := c.state.Project.Root
	c.mu.RUnlock()
	if root == "" {
		return fmt.Errorf("%s selection: no Project is open", operation.name())
	}
	if _, err := projectPath(root, change.Path); err != nil {
		return fmt.Errorf("%s selection: %w", operation.name(), err)
	}
	fresh, err := loadDiff(ctx, root, change, false, expectation.contextLines)
	if err != nil {
		return c.publishDiffError(operation, change, err)
	}
	if fresh.Binary {
		return fmt.Errorf("%s selection: %s has a binary diff; stage the whole file instead", operation.name(), change.Path)
	}
	if !fresh.Editable {
		return fmt.Errorf("%s selection: %s has no editable text diff", operation.name(), change.Path)
	}
	if size := len(fresh.OldText); size > maxTextBytes {
		return &TextTooLargeError{Path: change.Path, Size: int64(size), Limit: int64(maxTextBytes)}
	}
	if size := len(fresh.CurrentText); size > maxTextBytes {
		return &TextTooLargeError{Path: change.Path, Size: int64(size), Limit: int64(maxTextBytes)}
	}
	if fresh.Snapshot != expectation.snapshot {
		return fmt.Errorf("%s selection: %s changed in Git since the diff was loaded; refresh and select the %s again", operation.name(), change.Path, selection.describe())
	}
	hunkIndex, selected, err := selectDiffUnits(fresh, selection)
	if err != nil {
		return fmt.Errorf("%s selection: %w", operation.name(), err)
	}
	fullAddedFile := operation == unstageDiffOperation && change.Status == Added &&
		len(fresh.Hunks) == 1 && selectedUnitCount(fresh.Hunks[0]) == len(selected)
	if operation == unstageDiffOperation && fullAddedFile {
		result, commandErr := runGit(ctx, root, "reset", "-q", "--", change.Path)
		if commandErr != nil {
			return c.publishDiffError(operation, change, gitCommandError(result, commandErr))
		}
	} else {
		args := []string{"apply", "--cached", "--recount", "-"}
		var patch string
		switch operation {
		case stageDiffOperation:
			baseMissing := change.Area == Untracked || change.Status == Added
			patch = buildStagePatch(fresh, hunkIndex, selected, baseMissing)
		case unstageDiffOperation:
			patch = buildUndoPatch(fresh, hunkIndex, selected)
		default:
			patch = buildUndoPatch(fresh, hunkIndex, selected)
			args = []string{"apply", "--recount", "-"}
		}
		result, commandErr := runGitInput(ctx, root, patch, args...)
		if commandErr != nil {
			return c.publishDiffError(operation, change, gitCommandError(result, commandErr))
		}
	}
	preferred := []Change{{Path: change.Path, Area: WorkingTree}, {Path: change.Path, Area: Staged}}
	if operation == unstageDiffOperation {
		preferred = []Change{{Path: change.Path, Area: Staged}, {Path: change.Path, Area: WorkingTree}}
	}
	return c.refreshSourceControlNowPreferring(ctx, preferred...)
}

func selectedUnitCount(hunk DiffHunk) int {
	return len(splitDiffUnits(hunk))
}

func (c *Controller) publishDiffError(operation diffOperation, change Change, err error) error {
	key := KeyCouldNotDiscardLines
	switch operation {
	case stageDiffOperation:
		key = KeyCouldNotStageLines
	case unstageDiffOperation:
		key = KeyCouldNotUnstageLines
	}
	c.mu.Lock()
	c.publishNotificationLocked(&Notification{Summary: c.textLocked(key, change.Path), Detail: err.Error()}, notificationOperation)
	c.mu.Unlock()
	c.signal()
	return err
}

// StageDiffSelection writes only the selected hunk or line range into the real
// Git index. The working tree is never modified.
func (c *Controller) StageDiffSelection(ctx context.Context, change Change, selection DiffSelection) error {
	expectation, err := c.currentDiffExpectation(change, stageDiffOperation)
	if err != nil {
		return err
	}
	return c.executeDiffSelection(ctx, change, selection, stageDiffOperation, expectation)
}

// UnstageDiffSelection restores only the selected staged lines in the index.
func (c *Controller) UnstageDiffSelection(ctx context.Context, change Change, selection DiffSelection) error {
	expectation, err := c.currentDiffExpectation(change, unstageDiffOperation)
	if err != nil {
		return err
	}
	return c.executeDiffSelection(ctx, change, selection, unstageDiffOperation, expectation)
}

// RequestDiscardDiffSelection describes a partial discard without changing bytes.
func (c *Controller) RequestDiscardDiffSelection(change Change, selection DiffSelection) (DiscardConfirmation, error) {
	expectation, err := c.currentDiffExpectation(change, discardDiffOperation)
	if err != nil {
		return DiscardConfirmation{}, err
	}
	c.mu.RLock()
	diff := c.state.Diff
	if diff == nil {
		c.mu.RUnlock()
		return DiscardConfirmation{}, fmt.Errorf("discard selection: the diff for %s is not loaded", change.Path)
	}
	if diff.Snapshot != expectation.snapshot {
		c.mu.RUnlock()
		return DiscardConfirmation{}, fmt.Errorf("discard selection: %s changed in Git since the diff was loaded; refresh and select the %s again", change.Path, selection.describe())
	}
	_, _, err = selectDiffUnits(diff, selection)
	c.mu.RUnlock()
	if err != nil {
		return DiscardConfirmation{}, fmt.Errorf("discard selection: %w", err)
	}
	impact := c.text(KeyDiscardSelectionImpact, selection.describe(), change.Path)
	c.mu.Lock()
	defer c.mu.Unlock()
	confirmation := DiscardConfirmation{
		Path: change.Path, Impact: impact, change: change,
		selection: &selection, expectation: expectation,
		nonce: uint64(os.Getpid()) + c.diffVersion + c.statusVersion + 1,
	}
	c.pendingDiscard = &confirmation
	return confirmation, nil
}

func (c *Controller) discardDiffSelection(ctx context.Context, change Change, selection DiffSelection, expectation diffExpectation) error {
	return c.executeDiffSelection(ctx, change, selection, discardDiffOperation, expectation)
}
