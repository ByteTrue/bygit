package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
)

var errNotGitRepository = errors.New("not a Git repository")

// CommandError preserves system Git's complete output for diagnosis.
type CommandError struct {
	Operation string
	Output    string
	Err       error
}

func (e *CommandError) Error() string {
	message := fmt.Sprintf("git %s: %v", e.Operation, e.Err)
	if e.Output != "" {
		message += "\n" + e.Output
	}
	return message
}

func (e *CommandError) Unwrap() error { return e.Err }

type systemGit struct{}

func (systemGit) run(ctx context.Context, directory, operation string, args ...string) (string, error) {
	result, err := runGit(ctx, directory, args...)
	output := result.stdout + result.stderr
	if err != nil {
		return output, &CommandError{Operation: operation, Output: output, Err: err}
	}
	return output, nil
}

func (g systemGit) repositoryRoot(ctx context.Context, directory string) (string, error) {
	output, err := g.run(ctx, directory, "rev-parse", "rev-parse", "--show-toplevel")
	if err != nil {
		var commandError *CommandError
		if errors.As(err, &commandError) && strings.Contains(commandError.Output, "not a git repository") {
			return "", errNotGitRepository
		}
		return "", err
	}
	return strings.TrimSpace(output), nil
}

// ChangeArea identifies which Git state a change belongs to.
type ChangeArea uint8

const (
	WorkingTree ChangeArea = iota
	Staged
	Untracked
	Conflicts
	Stashed
)

// ChangeStatus describes the path-level Git modification.
type ChangeStatus uint8

const (
	Added ChangeStatus = iota
	Modified
	Deleted
	Renamed
	Copied
	TypeChanged
	Conflict
)

// Change is one classified path in Source Control.
type Change struct {
	Path           string
	OldPath        string
	Area           ChangeArea
	Status         ChangeStatus
	StashUntracked bool
	Submodule      SubmoduleState
}

func (c Change) OldPathOrPath() string {
	if c.OldPath != "" {
		return c.OldPath
	}
	return c.Path
}

type gitResult struct {
	command  string
	stdout   string
	stderr   string
	exitCode int
}

func runGit(ctx context.Context, root string, args ...string) (gitResult, error) {
	return runGitInput(ctx, root, "", args...)
}

func runGitInput(ctx context.Context, root, input string, args ...string) (gitResult, error) {
	return runGitInputEnv(ctx, root, input, nil, args...)
}

func runGitInputEnv(ctx context.Context, root, input string, environment []string, args ...string) (gitResult, error) {
	allArgs := append([]string{"--no-optional-locks"}, args...)
	cmd := exec.CommandContext(ctx, "git", allArgs...)
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), environment...)
	cmd.Env = append(cmd.Env, "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	result := gitResult{
		command:  "git " + strings.Join(allArgs, " "),
		stdout:   stdout.String(),
		stderr:   stderr.String(),
		exitCode: 0,
	}
	if err == nil {
		return result, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		result.exitCode = exit.ExitCode()
	}
	return result, err
}

func parseGitStatus(output string) ([]Change, error) {
	if output == "" {
		return nil, nil
	}
	records := strings.Split(output, "\x00")
	changes := make([]Change, 0, len(records))
	for i := 0; i < len(records); i++ {
		record := records[i]
		if record == "" {
			continue
		}
		if len(record) < 4 || record[2] != ' ' {
			return nil, fmt.Errorf("parse git status: malformed record %q", record)
		}
		x, y := record[0], record[1]
		path := record[3:]
		if x == '!' || y == '!' {
			continue
		}
		if x == '?' && y == '?' {
			changes = append(changes, Change{Path: path, Area: Untracked, Status: Added})
			continue
		}
		oldPath := ""
		if strings.ContainsRune("RC", rune(x)) || strings.ContainsRune("RC", rune(y)) {
			i++
			if i >= len(records) || records[i] == "" {
				return nil, fmt.Errorf("parse git status: rename %q has no original path", path)
			}
			oldPath = records[i]
		}
		if isUnmerged(x, y) {
			changes = append(changes, Change{Path: path, OldPath: oldPath, Area: Conflicts, Status: Conflict})
			continue
		}
		if x != ' ' && x != '?' {
			changes = append(changes, Change{Path: path, OldPath: oldPath, Area: Staged, Status: statusFromCode(x)})
		}
		if y != ' ' && y != '?' {
			changes = append(changes, Change{Path: path, OldPath: oldPath, Area: WorkingTree, Status: statusFromCode(y)})
		}
	}
	sort.Slice(changes, func(i, j int) bool {
		if changes[i].Area != changes[j].Area {
			return changes[i].Area < changes[j].Area
		}
		if changes[i].Path != changes[j].Path {
			return changes[i].Path < changes[j].Path
		}
		return changes[i].OldPath < changes[j].OldPath
	})
	return changes, nil
}

func isUnmerged(x, y byte) bool {
	return x == 'U' || y == 'U' || (x == 'A' && y == 'A') || (x == 'D' && y == 'D')
}

func statusFromCode(code byte) ChangeStatus {
	switch code {
	case 'A':
		return Added
	case 'D':
		return Deleted
	case 'R':
		return Renamed
	case 'C':
		return Copied
	case 'T':
		return TypeChanged
	default:
		return Modified
	}
}
