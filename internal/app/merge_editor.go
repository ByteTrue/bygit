package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// MergeSide identifies an input the user can apply to one conflict region.
type MergeSide uint8

const (
	MergeAcceptCurrent MergeSide = iota
	MergeAcceptIncoming
	MergeAcceptBoth
	MergeAcceptBase
)

// MergeConflict is one marker-delimited region in the working result.
//
// Start and End are byte offsets into the result text used for replacement.
// The exported line numbers are 1-based and refer to the conflict block,
// including its marker lines, for display only.
type MergeConflict struct {
	Index        int
	StartLine    int
	EndLine      int
	CurrentText  string
	IncomingText string
	BaseText     string
	HasBase      bool

	start int
	end   int
}

// MergeEditor exposes the three real Git stages and the live conflict scan of
// the working result. The result itself remains State.Document (and its entry
// in State.Documents); there is deliberately no second text/dirty model here.
type MergeEditor struct {
	Path            string
	BaseText        string
	CurrentText     string
	IncomingText    string
	BaseMissing     bool
	CurrentDeleted  bool
	IncomingDeleted bool
	Conflicts       []MergeConflict
	Unresolved      int
	HasMarkers      bool

	working string
}

// OpenMergeEditor loads the base/current/incoming stages off the UI thread and
// makes the working result the active document. It never stages or commits.
func (c *Controller) OpenMergeEditor(ctx context.Context, change Change) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if change.Area != Conflicts {
		return fmt.Errorf("open merge editor: %s is not a conflict", change.Path)
	}
	canonical := filepath.ToSlash(filepath.Clean(filepath.FromSlash(change.Path)))
	if canonical == "" || canonical == "." {
		return fmt.Errorf("open merge editor: conflict path is required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return fmt.Errorf("open merge editor: controller is closed")
	}
	if c.state.Project.Root == "" {
		return ErrNoProject
	}
	if _, err := projectPath(c.state.Project.Root, canonical); err != nil {
		return fmt.Errorf("open merge editor: %w", err)
	}
	if c.state.MergeEditor != nil && c.state.MergeEditor.Path != canonical && c.mergeEditorDirtyLocked() {
		return fmt.Errorf("open merge editor: save or discard Merge Editor changes for %s first", c.state.MergeEditor.Path)
	}
	c.mergeEditorVersion++
	version := c.mergeEditorVersion
	root := c.state.Project.Root
	projectRoot := c.state.Project.Root
	if c.state.MergeEditor == nil || c.state.MergeEditor.Path != canonical {
		c.state.MergeEditor = nil
	}
	c.state.MergeEditorLoading = true
	ctx = c.ctx
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		editor, err := loadMergeEditor(ctx, root, canonical)
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.closed || version != c.mergeEditorVersion || c.state.Project.Root != projectRoot {
			return
		}
		c.state.MergeEditorLoading = false
		if err != nil {
			c.publishNotificationLocked(&Notification{Summary: "Could not open Merge Editor for " + canonical, Detail: err.Error()}, notificationOperation)
			c.signalLocked()
			return
		}
		if ctx.Err() != nil {
			return
		}
		c.activateDocumentLocked(canonical, WorkingTree, editor.working)
		active := c.state.Document
		if active.Path == canonical && active.Area == WorkingTree {
			found := false
			for i := range c.state.Documents {
				if c.state.Documents[i].Path == canonical {
					c.state.Documents[i] = active
					found = true
					break
				}
			}
			if !found {
				c.state.Documents = append(c.state.Documents, active)
			}
		}
		c.state.MergeEditor = editor
		c.refreshMergeEditorLocked(canonical)
		c.signalLocked()
	}()
	return nil
}

func loadMergeEditor(ctx context.Context, root, path string) (*MergeEditor, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	readStage := func(revision string) (string, bool, error) {
		result, err := runGit(ctx, root, "show", revision+":"+path)
		if err != nil {
			// A missing stage is normal for add/add, modify/delete, and delete/
			// modify conflicts. Absence is tracked explicitly so a deleted side is
			// never completed as an empty file.
			return "", false, nil
		}
		if len(result.stdout) > maxTextBytes {
			return "", false, &TextTooLargeError{Path: path, Size: int64(len(result.stdout)), Limit: maxTextBytes}
		}
		if !utf8.ValidString(result.stdout) {
			return "", false, fmt.Errorf("read %s: binary or non-UTF-8 file", path)
		}
		return result.stdout, true, nil
	}
	result, err := runGit(ctx, root, "ls-files", "-u", "-z", "--", path)
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	if strings.TrimSpace(result.stdout) == "" {
		return nil, fmt.Errorf("%s is not an unresolved conflict", path)
	}
	base, basePresent, err := readStage(":1")
	if err != nil {
		return nil, fmt.Errorf("load base version: %w", err)
	}
	current, currentPresent, err := readStage(":2")
	if err != nil {
		return nil, fmt.Errorf("load current version: %w", err)
	}
	incoming, incomingPresent, err := readStage(":3")
	if err != nil {
		return nil, fmt.Errorf("load incoming version: %w", err)
	}
	workingPath, err := projectPath(root, path)
	if err != nil {
		return nil, err
	}
	contents, err := os.ReadFile(workingPath)
	if errors.Is(err, os.ErrNotExist) {
		// Git may leave the worktree path absent for modify/delete conflicts.
		// Seed the editable result from the surviving stage instead of making an
		// absent side look like an intentionally empty file.
		contents = nil
		if currentPresent {
			contents = []byte(current)
		} else if incomingPresent {
			contents = []byte(incoming)
		}
	} else if err != nil {
		return nil, fmt.Errorf("read working result for %s: %w", path, err)
	}
	if len(contents) > maxTextBytes {
		return nil, &TextTooLargeError{Path: path, Size: int64(len(contents)), Limit: maxTextBytes}
	}
	resultText := string(contents)
	if !utf8.ValidString(resultText) {
		return nil, fmt.Errorf("read working result for %s: binary or non-UTF-8 file", path)
	}
	return &MergeEditor{
		Path:            path,
		BaseText:        base,
		CurrentText:     current,
		IncomingText:    incoming,
		BaseMissing:     !basePresent,
		CurrentDeleted:  !currentPresent,
		IncomingDeleted: !incomingPresent,
		working:         resultText,
	}, nil
}

// AcceptMergeFile replaces the whole result with one entire side. It is used
// for modify/delete conflicts, where accepting a text region is meaningless.
func (c *Controller) AcceptMergeFile(side MergeSide) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.MergeEditor == nil {
		return fmt.Errorf("accept merge file: no Merge Editor is open")
	}
	editor := c.state.MergeEditor
	var text string
	switch side {
	case MergeAcceptCurrent:
		if editor.CurrentDeleted {
			return fmt.Errorf("accept merge file: current (ours) deleted %s", editor.Path)
		}
		text = editor.CurrentText
	case MergeAcceptIncoming:
		if editor.IncomingDeleted {
			return fmt.Errorf("accept merge file: incoming (theirs) deleted %s", editor.Path)
		}
		text = editor.IncomingText
	default:
		return fmt.Errorf("accept merge file: side %d does not identify one version", side)
	}
	if err := c.setMergeEditorTextLocked(editor.Path, text); err != nil {
		return err
	}
	c.signalLocked()
	return nil
}

// EditMergeResult updates the working result without writing or staging it.
func (c *Controller) EditMergeResult(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.MergeEditor == nil {
		return fmt.Errorf("edit merge result: no Merge Editor is open")
	}
	return c.setMergeEditorTextLocked(c.state.MergeEditor.Path, text)
}

// AcceptMergeRegion replaces one marker block in the live result with the
// selected input (or both inputs). It does not stage the file.
func (c *Controller) AcceptMergeRegion(index int, side MergeSide) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.MergeEditor == nil {
		return fmt.Errorf("accept merge region: no Merge Editor is open")
	}
	path := c.state.MergeEditor.Path
	text, err := c.mergeEditorTextLocked(path)
	if err != nil {
		return err
	}
	conflicts, _ := parseMergeConflicts(text)
	if index < 0 || index >= len(conflicts) {
		return fmt.Errorf("accept merge region: conflict %d is no longer present", index)
	}
	replacement, err := mergeConflictReplacement(conflicts[index], side)
	if err != nil {
		return err
	}
	conflict := conflicts[index]
	result := text[:conflict.start] + replacement + text[conflict.end:]
	if err := c.setMergeEditorTextLocked(path, result); err != nil {
		return err
	}
	c.signalLocked()
	return nil
}

func mergeConflictReplacement(conflict MergeConflict, side MergeSide) (string, error) {
	switch side {
	case MergeAcceptCurrent:
		return conflict.CurrentText, nil
	case MergeAcceptIncoming:
		return conflict.IncomingText, nil
	case MergeAcceptBoth:
		current, incoming := conflict.CurrentText, conflict.IncomingText
		if current != "" && incoming != "" && !strings.HasSuffix(current, "\n") {
			current += "\n"
		}
		return current + incoming, nil
	case MergeAcceptBase:
		if !conflict.HasBase {
			return "", fmt.Errorf("accept merge region: conflict %d has no base section", conflict.Index+1)
		}
		return conflict.BaseText, nil
	default:
		return "", fmt.Errorf("accept merge region: unknown side %d", side)
	}
}

// SaveMergeEditor writes the current result to disk but leaves the Git index
// conflicted. Staging is a separate, explicit Complete operation.
func (c *Controller) SaveMergeEditor(ctx context.Context) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	if c.state.MergeEditor == nil {
		c.mu.RUnlock()
		return fmt.Errorf("save merge editor: no Merge Editor is open")
	}
	path := c.state.MergeEditor.Path
	root := c.state.Project.Root
	text, err := c.mergeEditorTextLocked(path)
	c.mu.RUnlock()
	if err != nil {
		return fmt.Errorf("save merge editor: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	fullPath, err := projectPath(root, path)
	if err != nil {
		return fmt.Errorf("save merge editor: %w", err)
	}
	if err := os.WriteFile(fullPath, []byte(text), 0o644); err != nil {
		return fmt.Errorf("save merge editor %s: %w", path, err)
	}
	c.mu.Lock()
	if root != c.state.Project.Root {
		c.mu.Unlock()
		return fmt.Errorf("save merge editor: Project changed")
	}
	c.markMergeEditorSavedLocked(path, text)
	if err := c.removeRecoveryLocked(root, path); err != nil {
		c.mu.Unlock()
		return err
	}
	c.refreshMergeEditorLocked(path)
	c.mu.Unlock()
	if err := c.refreshSourceControlNow(ctx, &Change{Path: path, Area: Conflicts}); err != nil {
		return err
	}
	return nil
}

// CompleteMergeEditor resolves one file in Git: it refuses leftover markers,
// saves the result, stages only that path, and lets Git continue the merge
// only when no unmerged paths remain.
func (c *Controller) CompleteMergeEditor(ctx context.Context) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	if c.state.MergeEditor == nil {
		c.mu.RUnlock()
		return fmt.Errorf("complete merge editor: no Merge Editor is open")
	}
	path := c.state.MergeEditor.Path
	root := c.state.Project.Root
	text, err := c.mergeEditorTextLocked(path)
	if err != nil {
		c.mu.RUnlock()
		return fmt.Errorf("complete merge editor: %w", err)
	}
	currentDeleted := c.state.MergeEditor.CurrentDeleted
	incomingDeleted := c.state.MergeEditor.IncomingDeleted
	currentText := c.state.MergeEditor.CurrentText
	incomingText := c.state.MergeEditor.IncomingText
	conflicts, hasMarkers := parseMergeConflicts(text)
	otherUnsaved := make([]string, 0)
	for _, unsaved := range c.unsavedPathsLocked() {
		if unsaved != path {
			otherUnsaved = append(otherUnsaved, unsaved)
		}
	}
	c.mu.RUnlock()
	if hasMarkers {
		return fmt.Errorf("complete merge editor: resolve the remaining conflict markers in %s first", path)
	}
	if len(conflicts) > 0 {
		return fmt.Errorf("complete merge editor: resolve the remaining conflict markers in %s first", path)
	}
	if len(otherUnsaved) > 0 {
		return fmt.Errorf("complete merge editor: save or discard other unsaved changes first: %s", strings.Join(otherUnsaved, ", "))
	}
	if currentDeleted || incomingDeleted {
		if currentDeleted && incomingDeleted {
			return fmt.Errorf("complete merge editor: both versions deleted %s; resolve the deletion explicitly", path)
		}
		surviving := incomingText
		if incomingDeleted {
			surviving = currentText
		}
		if text == "" && surviving != "" {
			return fmt.Errorf("complete merge editor: %s is deleted on one side; the result is empty. Resolve as deleted or keep the surviving version instead of writing an empty file", path)
		}
	}
	fullPath, err := projectPath(root, path)
	if err != nil {
		return fmt.Errorf("complete merge editor: %w", err)
	}
	if err := os.WriteFile(fullPath, []byte(text), 0o644); err != nil {
		return fmt.Errorf("complete merge editor: save %s: %w", path, err)
	}
	c.mu.Lock()
	if root != c.state.Project.Root {
		c.mu.Unlock()
		return fmt.Errorf("complete merge editor: Project changed")
	}
	c.markMergeEditorSavedLocked(path, text)
	_ = c.removeRecoveryLocked(root, path)
	c.mu.Unlock()

	result, err := runGit(ctx, root, "add", "-A", "--", path)
	if err != nil {
		return c.publishGitError("Could not mark "+path+" resolved", result, err)
	}
	return c.finishMergeEditorResolution(ctx, root)
}

// ResolveMergeDeletion records a modify/delete conflict as a deletion. It
// removes the worktree file and stages the removal with git rm, which also
// clears the unmerged index entry, then uses the same completion path as text
// resolutions.
func (c *Controller) ResolveMergeDeletion(ctx context.Context, side MergeSide) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()
	c.mu.RLock()
	if c.state.MergeEditor == nil {
		c.mu.RUnlock()
		return fmt.Errorf("resolve merge deletion: no Merge Editor is open")
	}
	path := c.state.MergeEditor.Path
	root := c.state.Project.Root
	deleted := false
	switch side {
	case MergeAcceptCurrent:
		deleted = c.state.MergeEditor.CurrentDeleted
	case MergeAcceptIncoming:
		deleted = c.state.MergeEditor.IncomingDeleted
	default:
		c.mu.RUnlock()
		return fmt.Errorf("resolve merge deletion: side %d does not identify one version", side)
	}
	if !deleted {
		c.mu.RUnlock()
		return fmt.Errorf("resolve merge deletion: %s is not deleted on the selected side", path)
	}
	if c.mergeEditorDirtyLocked() {
		c.mu.RUnlock()
		return fmt.Errorf("resolve merge deletion: save or discard Merge Editor changes first")
	}
	otherUnsaved := make([]string, 0)
	for _, unsaved := range c.unsavedPathsLocked() {
		if unsaved != path {
			otherUnsaved = append(otherUnsaved, unsaved)
		}
	}
	c.mu.RUnlock()
	if len(otherUnsaved) > 0 {
		return fmt.Errorf("resolve merge deletion: save or discard other unsaved changes first: %s", strings.Join(otherUnsaved, ", "))
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	result, err := runGit(ctx, root, "rm", "-f", "--", path)
	if err != nil {
		return c.publishGitError("Could not resolve "+path+" as deleted", result, err)
	}
	c.mu.Lock()
	if c.state.MergeEditor == nil || c.state.MergeEditor.Path != path || c.state.Project.Root != root {
		c.mu.Unlock()
		return fmt.Errorf("resolve merge deletion: Merge Editor changed")
	}
	c.forgetMergeEditorDocumentLocked(root, path)
	c.mergeEditorVersion++
	c.state.MergeEditor = nil
	c.state.MergeEditorLoading = false
	c.mu.Unlock()
	return c.finishMergeEditorResolution(ctx, root)
}

func (c *Controller) forgetMergeEditorDocumentLocked(root, path string) {
	c.closeDocumentLocked(path)
	if c.state.Document.Path == path {
		active := Document{}
		if len(c.state.Documents) > 0 {
			active = c.state.Documents[0]
		}
		c.setActiveDocumentLocked(active)
	}
	c.savedText = c.savedTexts[c.state.Document.Path]
	delete(c.savedTexts, path)
	for key := range c.drafts {
		if key.Path == path {
			delete(c.drafts, key)
		}
	}
	recoveries := c.state.Recoveries[:0]
	for _, recovery := range c.state.Recoveries {
		if recovery.Path != path {
			recoveries = append(recoveries, recovery)
		}
	}
	c.state.Recoveries = recoveries
	_ = c.removeRecoveryLocked(root, path)
	if c.state.Diff != nil && c.state.Diff.Path == path {
		c.state.Diff = nil
		c.state.DiffLoading = false
	}
	if c.state.Selected != nil && c.state.Selected.Path == path {
		c.state.Selected = nil
	}
}

func (c *Controller) finishMergeEditorResolution(ctx context.Context, root string) error {
	c.mu.Lock()
	if root != c.state.Project.Root {
		c.mu.Unlock()
		return fmt.Errorf("complete merge editor: Project changed")
	}
	c.mergeEditorVersion++
	c.state.MergeEditor = nil
	c.state.MergeEditorLoading = false
	c.mu.Unlock()

	remaining, err := unmergedPaths(ctx, root)
	if err != nil {
		c.RefreshSourceControl()
		return err
	}
	mergeState, mergeErr := readMergeState(ctx, root)
	if mergeErr != nil {
		c.RefreshSourceControl()
		return mergeErr
	}
	if len(remaining) > 0 {
		if err := c.refreshSourceControlNow(ctx, nil); err != nil {
			return err
		}
		c.mu.Lock()
		c.publishNotificationLocked(&Notification{
			Summary: "Conflict resolved",
			Detail:  fmt.Sprintf("%d conflicted file(s) still need resolution", len(remaining)),
			Success: true,
		}, notificationOperation)
		c.signalLocked()
		c.mu.Unlock()
		return nil
	}
	var detail string
	if mergeState.InProgress {
		result, err := runGitInputEnv(ctx, root, "", []string{"GIT_EDITOR=true"}, "merge", "--continue")
		if err != nil {
			if refreshErr := c.refreshSourceControlNow(ctx, nil); refreshErr != nil {
				return refreshErr
			}
			return c.publishGitError("Could not complete merge", result, err)
		}
		detail = strings.TrimSpace(result.command + "\n" + result.stdout + result.stderr)
		if err := c.reloadDocumentsAfterBranchSwitch(root, c.resolvedRoot); err != nil {
			return err
		}
		if err := c.refreshBranches(ctx, root); err != nil {
			return err
		}
		if err := c.refreshSourceControlNow(ctx, nil); err != nil {
			return err
		}
	} else if err := c.refreshSourceControlNow(ctx, nil); err != nil {
		return err
	}
	c.mu.Lock()
	summary := "Conflict resolved"
	if mergeState.InProgress {
		summary = "Merge completed"
	}
	c.publishNotificationLocked(&Notification{Summary: summary, Detail: detail, Success: true}, notificationOperation)
	c.signalLocked()
	c.mu.Unlock()
	return nil
}

// CancelMergeEditor closes the editor only when its result has already been
// saved. A dirty result must be saved or explicitly discarded first.
func (c *Controller) CancelMergeEditor() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.MergeEditor == nil && !c.state.MergeEditorLoading {
		return nil
	}
	if c.mergeEditorDirtyLocked() {
		return fmt.Errorf("cancel merge editor: save or discard Merge Editor changes first")
	}
	c.mergeEditorVersion++
	c.state.MergeEditor = nil
	c.state.MergeEditorLoading = false
	c.signalLocked()
	return nil
}

// DiscardMergeEditor explicitly reloads the on-disk working result, including
// its conflict markers, and drops unsaved Merge Editor edits.
func (c *Controller) DiscardMergeEditor(ctx context.Context) error {
	c.mu.RLock()
	if c.state.MergeEditor == nil {
		c.mu.RUnlock()
		return fmt.Errorf("discard merge editor: no Merge Editor is open")
	}
	path := c.state.MergeEditor.Path
	root := c.state.Project.Root
	c.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	fullPath, err := projectPath(root, path)
	if err != nil {
		return err
	}
	contents, err := os.ReadFile(fullPath)
	if errors.Is(err, os.ErrNotExist) {
		contents = nil
	} else if err != nil {
		return fmt.Errorf("discard merge editor: read %s: %w", path, err)
	}
	text := string(contents)
	if !utf8.ValidString(text) {
		return fmt.Errorf("discard merge editor: %s is binary or non-UTF-8", path)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.MergeEditor == nil || c.state.MergeEditor.Path != path {
		return fmt.Errorf("discard merge editor: Merge Editor changed")
	}
	if c.state.Document.Path == path && c.state.Document.Area == WorkingTree {
		c.state.Document.Text = text
		c.state.Document.Dirty = false
		c.savedText = text
	}
	c.savedTexts[path] = text
	found := false
	for i := range c.state.Documents {
		if c.state.Documents[i].Path == path {
			c.state.Documents[i].Text = text
			c.state.Documents[i].Dirty = false
			c.state.Documents[i].Area = WorkingTree
			found = true
		}
	}
	if !found && c.state.Document.Path == path {
		c.state.Documents = append(c.state.Documents, c.state.Document)
	}
	delete(c.drafts, documentKey{Path: path, Area: WorkingTree})
	if err := c.removeRecoveryLocked(root, path); err != nil {
		return err
	}
	if c.state.Diff != nil && c.state.Diff.Path == path && c.state.Diff.Area == Conflicts {
		c.state.Diff.CurrentText = text
		c.state.Diff.Dirty = false
	}
	c.refreshMergeEditorLocked(path)
	c.signalLocked()
	return nil
}

func (c *Controller) mergeEditorDocumentLocked(path string) (Document, bool) {
	if c.state.Document.Path == path && c.state.Document.Area == WorkingTree {
		return c.state.Document, true
	}
	for _, document := range c.state.Documents {
		if document.Path == path && document.Area == WorkingTree {
			return document, true
		}
	}
	return Document{}, false
}

func (c *Controller) mergeEditorTextLocked(path string) (string, error) {
	document, ok := c.mergeEditorDocumentLocked(path)
	if !ok {
		return "", fmt.Errorf("%s is no longer open", path)
	}
	return document.Text, nil
}

func (c *Controller) mergeEditorDirtyLocked() bool {
	if c.state.MergeEditor == nil {
		return false
	}
	document, ok := c.mergeEditorDocumentLocked(c.state.MergeEditor.Path)
	return ok && document.Dirty
}

func (c *Controller) setMergeEditorTextLocked(path, text string) error {
	if c.state.Document.Path == path && c.state.Document.Area == WorkingTree {
		if err := c.editDocumentLocked(text); err != nil {
			return err
		}
	} else {
		index := -1
		for i := range c.state.Documents {
			if c.state.Documents[i].Path == path && c.state.Documents[i].Area == WorkingTree {
				index = i
				break
			}
		}
		if index < 0 {
			return fmt.Errorf("%s is no longer open", path)
		}
		document := c.state.Documents[index]
		if text == document.Text {
			return nil
		}
		for _, recovery := range c.state.Recoveries {
			if recovery.Path == path {
				return fmt.Errorf("resolve recovery for %s first", path)
			}
		}
		dirty := text != c.savedTexts[path]
		var err error
		if dirty {
			err = c.saveRecoveryLocked(c.state.Project.Root, path, text)
		} else {
			err = c.removeRecoveryLocked(c.state.Project.Root, path)
		}
		if err != nil {
			return err
		}
		document.Text = text
		document.Dirty = dirty
		c.state.Documents[index] = document
	}
	if c.state.Diff != nil && c.state.Diff.Path == path && c.state.Diff.Area == Conflicts {
		document, _ := c.mergeEditorDocumentLocked(path)
		c.state.Diff.CurrentText = document.Text
		c.state.Diff.Dirty = document.Dirty
	}
	c.refreshMergeEditorLocked(path)
	return nil
}

func (c *Controller) refreshMergeEditorLocked(path string) {
	if c.state.MergeEditor == nil || c.state.MergeEditor.Path != path {
		return
	}
	text, err := c.mergeEditorTextLocked(path)
	if err != nil {
		return
	}
	conflicts, hasMarkers := parseMergeConflicts(text)
	c.state.MergeEditor.Conflicts = conflicts
	c.state.MergeEditor.Unresolved = len(conflicts)
	c.state.MergeEditor.HasMarkers = hasMarkers
}

func (c *Controller) reconcileMergeEditorLocked() {
	if c.state.MergeEditor == nil {
		return
	}
	path := c.state.MergeEditor.Path
	for _, change := range c.state.Changes {
		if change.Path == path && change.Area == Conflicts {
			c.refreshMergeEditorLocked(path)
			return
		}
	}
	c.mergeEditorVersion++
	c.state.MergeEditor = nil
	c.state.MergeEditorLoading = false
}

func (c *Controller) markMergeEditorSavedLocked(path, written string) {
	if c.state.Document.Path == path && c.state.Document.Area == WorkingTree {
		c.completeSaveLocked(Document{Path: path, Area: WorkingTree, Text: written})
		return
	}
	for i := range c.state.Documents {
		if c.state.Documents[i].Path != path {
			continue
		}
		document := c.state.Documents[i]
		document.Dirty = document.Text != written
		c.state.Documents[i] = document
		c.savedTexts[path] = written
		key := documentKey{Path: path, Area: WorkingTree}
		if draft, ok := c.drafts[key]; ok && draft.Text == written {
			delete(c.drafts, key)
		}
		return
	}
}

func unmergedPaths(ctx context.Context, root string) ([]string, error) {
	result, err := runGit(ctx, root, "diff", "--name-only", "--diff-filter=U", "-z")
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	paths := strings.Split(result.stdout, "\x00")
	joined := paths[:0]
	for _, path := range paths {
		if path != "" {
			joined = append(joined, path)
		}
	}
	return joined, nil
}

func mergeLineContent(line string) string {
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
}

func isMergeStart(line string) bool { return strings.HasPrefix(mergeLineContent(line), "<<<<<<<") }
func isMergeBase(line string) bool  { return strings.HasPrefix(mergeLineContent(line), "|||||||") }
func isMergeSep(line string) bool   { return strings.HasPrefix(mergeLineContent(line), "=======") }
func isMergeEnd(line string) bool   { return strings.HasPrefix(mergeLineContent(line), ">>>>>>>") }

// parseMergeConflicts scans the working result. Marker offsets always refer to
// the supplied text, so accepting a region cannot silently apply to stale
// offsets: every accept call rescans first.
func parseMergeConflicts(text string) ([]MergeConflict, bool) {
	type sourceLine struct {
		raw        string
		start, end int
	}
	lines := make([]sourceLine, 0)
	for start := 0; start < len(text); {
		end := strings.IndexByte(text[start:], '\n')
		if end < 0 {
			lines = append(lines, sourceLine{raw: text[start:], start: start, end: len(text)})
			break
		}
		end += start + 1
		lines = append(lines, sourceLine{raw: text[start:end], start: start, end: end})
		start = end
	}
	conflicts := make([]MergeConflict, 0)
	hasMarkers := false
	for i := 0; i < len(lines); {
		if !isMergeStart(lines[i].raw) {
			if isMergeEnd(lines[i].raw) || isMergeBase(lines[i].raw) {
				hasMarkers = true
			}
			i++
			continue
		}
		hasMarkers = true
		blockStart := i
		separator := -1
		baseMarker := -1
		j := i + 1
		for ; j < len(lines); j++ {
			line := lines[j].raw
			if isMergeBase(line) && separator < 0 && baseMarker < 0 {
				baseMarker = j
				continue
			}
			if isMergeSep(line) && separator < 0 {
				separator = j
				break
			}
			if isMergeEnd(line) || isMergeStart(line) {
				break
			}
		}
		if separator < 0 || j >= len(lines) {
			i++
			continue
		}
		endMarker := -1
		for k := j + 1; k < len(lines); k++ {
			if isMergeEnd(lines[k].raw) {
				endMarker = k
				break
			}
			if isMergeStart(lines[k].raw) {
				break
			}
		}
		if endMarker < 0 {
			i++
			continue
		}
		currentEnd := separator
		if baseMarker >= 0 {
			currentEnd = baseMarker
		}
		currentText := text[lines[blockStart].end:lines[currentEnd].start]
		incomingText := text[lines[separator].end:lines[endMarker].start]
		conflict := MergeConflict{
			Index:        len(conflicts),
			StartLine:    blockStart + 1,
			EndLine:      endMarker + 1,
			CurrentText:  currentText,
			IncomingText: incomingText,
			start:        lines[blockStart].start,
			end:          lines[endMarker].end,
		}
		if baseMarker >= 0 {
			conflict.HasBase = true
			conflict.BaseText = text[lines[baseMarker].end:lines[separator].start]
		}
		conflicts = append(conflicts, conflict)
		i = endMarker + 1
	}
	return conflicts, hasMarkers
}
