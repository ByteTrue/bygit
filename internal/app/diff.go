package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// DiffLayout controls how the same structured changes are presented.
type DiffLayout uint8

const (
	Split DiffLayout = iota
	Inline
)

// DiffLineKind identifies a line's role in a unified diff hunk.
type DiffLineKind uint8

const (
	ContextLine DiffLineKind = iota
	DeletedLine
	AddedLine
)

// DiffLine is one line with stable old and new file numbers.
type DiffLine struct {
	Kind      DiffLineKind
	Text      string
	OldNumber int
	NewNumber int
	NoNewline bool
}

// DiffHunk is a contiguous changed region and its surrounding context.
type DiffHunk struct {
	OldStart, OldLines int
	NewStart, NewLines int
	Section            string
	Lines              []DiffLine
}

// DiffView is the selected file's review data, independent of any UI toolkit.
type DiffView struct {
	Path             string
	OldPath          string
	Area             ChangeArea
	Layout           DiffLayout
	IgnoreWhitespace bool
	ContextLines     int
	Binary           bool
	Editable         bool
	Dirty            bool
	OldText          string
	TheirsText       string
	CurrentText      string
	Hunks            []DiffHunk
	rawHunks         [][][]byte
	// Snapshot fingerprints the exact base, worktree/index text, and parsed hunks
	// that a partial operation was selected from. Git must be re-read before a
	// hunk or line operation; a different fingerprint rejects the stale selection.
	Snapshot string
}

func loadDiff(ctx context.Context, root string, change Change, ignoreWhitespace bool, contextLines int) (*DiffView, error) {
	diff := &DiffView{
		Path: change.Path, OldPath: change.OldPath, Area: change.Area,
		Layout: Split, IgnoreWhitespace: ignoreWhitespace, ContextLines: contextLines,
	}
	args := []string{"diff", "--no-ext-diff", "--no-textconv", "--no-color", "--find-renames"}
	if ignoreWhitespace {
		args = append(args, "--ignore-all-space")
	}
	args = append(args, fmt.Sprintf("--unified=%d", contextLines))
	var result gitResult
	var err error
	switch change.Area {
	case WorkingTree:
		args = append(args, "--", change.Path)
		result, err = runGit(ctx, root, args...)
	case Conflicts:
		// Review the working resolution relative to our conflict stage.
		args = append(args, "--ours", "--", change.Path)
		result, err = runGit(ctx, root, args...)
	case Staged:
		args = append(args, "--cached", "--", change.Path)
		result, err = runGit(ctx, root, args...)
	case Untracked:
		path, joinErr := projectPath(root, change.Path)
		if joinErr != nil {
			return nil, joinErr
		}
		args = append(args, "--no-index", "--", "/dev/null", path)
		result, err = runGit(ctx, root, args...)
		if result.exitCode == 1 {
			err = nil
		}
	default:
		return nil, fmt.Errorf("load diff: unsupported change area %d", change.Area)
	}
	if err != nil {
		return nil, gitCommandError(result, err)
	}
	if strings.Contains(result.stdout, "GIT binary patch") || strings.Contains(result.stdout, "Binary files ") {
		diff.Binary = true
		return diff, nil
	}
	if err := loadDiffTexts(ctx, root, change, diff); err != nil {
		return nil, err
	}
	diff.Editable = true
	hunks, rawHunks, err := parseUnifiedDiffWithRaw(result.stdout)
	if err != nil {
		return nil, fmt.Errorf("load diff for %s: %w", change.Path, err)
	}
	diff.Hunks = hunks
	diff.rawHunks = rawHunks
	diff.Snapshot = diffSnapshot(diff)
	return diff, nil
}

func diffSnapshot(diff *DiffView) string {
	hash := sha256.New()
	fmt.Fprintf(hash, "%s\x00%s\x00%d\x00%t\x00%d\x00", diff.Path, diff.OldPath, diff.Area, diff.IgnoreWhitespace, diff.ContextLines)
	hash.Write([]byte(diff.OldText))
	hash.Write([]byte{0})
	hash.Write([]byte(diff.CurrentText))
	hash.Write([]byte{0})
	for _, hunk := range diff.Hunks {
		fmt.Fprintf(hash, "%d,%d,%d,%d,%s\x00", hunk.OldStart, hunk.OldLines, hunk.NewStart, hunk.NewLines, hunk.Section)
		for _, line := range hunk.Lines {
			fmt.Fprintf(hash, "%d,%d,%d,%t,%s\x00", line.Kind, line.OldNumber, line.NewNumber, line.NoNewline, line.Text)
		}
	}
	return fmt.Sprintf("%x", hash.Sum(nil))
}

func loadDiffTexts(ctx context.Context, root string, change Change, diff *DiffView) error {
	readBlob := func(revision, path string, missingOK bool) (string, error) {
		result, err := runGit(ctx, root, "show", revision+":"+path)
		if err != nil {
			if missingOK {
				return "", nil
			}
			return "", gitCommandError(result, err)
		}
		return result.stdout, nil
	}
	var err error
	switch change.Area {
	case WorkingTree:
		diff.OldText, err = readBlob("", change.Path, change.Status == Added)
	case Staged:
		diff.OldText, err = readBlob("HEAD", change.OldPathOrPath(), change.Status == Added)
	case Conflicts:
		diff.OldText, err = readBlob(":2", change.Path, true)
		if err == nil {
			diff.TheirsText, err = readBlob(":3", change.Path, true)
		}
	case Untracked:
		diff.OldText = ""
	}
	if err != nil {
		return fmt.Errorf("load original text for %s: %w", change.Path, err)
	}
	if change.Area == Staged {
		if change.Status == Deleted {
			diff.CurrentText = ""
		} else {
			diff.CurrentText, err = readBlob("", change.Path, false)
		}
	} else if change.Status == Deleted {
		diff.CurrentText = ""
	} else {
		path, pathErr := projectPath(root, change.Path)
		if pathErr != nil {
			return pathErr
		}
		contents, readErr := os.ReadFile(path)
		if errors.Is(readErr, os.ErrNotExist) && change.Area == Conflicts {
			diff.CurrentText = ""
		} else if readErr != nil {
			return fmt.Errorf("read current text for %s: %w", change.Path, readErr)
		} else {
			diff.CurrentText = string(contents)
		}
	}
	if err != nil {
		return fmt.Errorf("load current text for %s: %w", change.Path, err)
	}
	return nil
}

func projectPath(root, name string) (string, error) {
	if name == "" || filepath.IsAbs(name) {
		return "", fmt.Errorf("invalid Project-relative path %q", name)
	}
	path := filepath.Join(root, filepath.FromSlash(name))
	relative, err := filepath.Rel(root, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q leaves the Project", name)
	}
	return path, nil
}

func gitCommandError(result gitResult, err error) error {
	detail := strings.TrimSpace(result.stdout + "\n" + result.stderr)
	if detail == "" {
		detail = err.Error()
	}
	return fmt.Errorf("%s failed: %s", redactCredentialText(result.command), redactCredentialText(detail))
}

var hunkHeader = regexp.MustCompile(`^@@ -([0-9]+)(?:,([0-9]+))? \+([0-9]+)(?:,([0-9]+))? @@(?: (.*))?$`)

func parseUnifiedDiff(output string) ([]DiffHunk, error) {
	hunks, _, err := parseUnifiedDiffWithRaw(output)
	return hunks, err
}

func parseUnifiedDiffWithRaw(output string) ([]DiffHunk, [][][]byte, error) {
	lines := strings.Split(output, "\n")
	var hunks []DiffHunk
	var rawHunks [][][]byte
	var current *DiffHunk
	oldNumber, newNumber := 0, 0
	for _, raw := range lines {
		line := strings.TrimSuffix(raw, "\r")
		if strings.HasPrefix(line, "@@ ") {
			match := hunkHeader.FindStringSubmatch(line)
			if match == nil {
				return nil, nil, fmt.Errorf("malformed hunk header %q", line)
			}
			values := make([]int, 4)
			for i := range values {
				if match[i+1] == "" {
					values[i] = 1
					continue
				}
				value, err := strconv.Atoi(match[i+1])
				if err != nil {
					return nil, nil, fmt.Errorf("malformed hunk header %q: %w", line, err)
				}
				values[i] = value
			}
			hunks = append(hunks, DiffHunk{
				OldStart: values[0], OldLines: values[1], NewStart: values[2], NewLines: values[3], Section: match[5],
			})
			current = &hunks[len(hunks)-1]
			rawHunks = append(rawHunks, nil)
			oldNumber, newNumber = values[0], values[2]
			continue
		}
		if current == nil {
			continue
		}
		if strings.HasPrefix(raw, "diff --git ") {
			current = nil
			continue
		}
		if raw == `\ No newline at end of file` {
			if len(current.Lines) == 0 {
				return nil, nil, fmt.Errorf("newline marker without a line")
			}
			current.Lines[len(current.Lines)-1].NoNewline = true
			continue
		}
		if raw == "" {
			continue
		}
		content := raw[1:]
		text := strings.TrimSuffix(content, "\r")
		switch raw[0] {
		case ' ':
			current.Lines = append(current.Lines, DiffLine{Kind: ContextLine, Text: text, OldNumber: oldNumber, NewNumber: newNumber})
			rawHunks[len(rawHunks)-1] = append(rawHunks[len(rawHunks)-1], []byte(content))
			oldNumber++
			newNumber++
		case '-':
			current.Lines = append(current.Lines, DiffLine{Kind: DeletedLine, Text: text, OldNumber: oldNumber})
			rawHunks[len(rawHunks)-1] = append(rawHunks[len(rawHunks)-1], []byte(content))
			oldNumber++
		case '+':
			current.Lines = append(current.Lines, DiffLine{Kind: AddedLine, Text: text, NewNumber: newNumber})
			rawHunks[len(rawHunks)-1] = append(rawHunks[len(rawHunks)-1], []byte(content))
			newNumber++
		default:
			return nil, nil, fmt.Errorf("unexpected hunk line %q", raw)
		}
	}
	return hunks, rawHunks, nil
}

func cloneDiff(diff *DiffView) *DiffView {
	if diff == nil {
		return nil
	}
	clone := *diff
	clone.Hunks = make([]DiffHunk, len(diff.Hunks))
	for i, hunk := range diff.Hunks {
		clone.Hunks[i] = hunk
		clone.Hunks[i].Lines = append([]DiffLine(nil), hunk.Lines...)
	}
	clone.rawHunks = make([][][]byte, len(diff.rawHunks))
	for i, hunk := range diff.rawHunks {
		clone.rawHunks[i] = make([][]byte, len(hunk))
		for j, line := range hunk {
			clone.rawHunks[i][j] = append([]byte(nil), line...)
		}
	}
	return &clone
}
