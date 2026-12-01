package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

var errNotGitRepository = errors.New("not a Git repository")

// CommandError preserves system Git's complete combined output for diagnosis.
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
	command := exec.CommandContext(ctx, "git", args...)
	command.Dir = directory
	var output bytes.Buffer
	command.Stdout = &output
	command.Stderr = &output
	err := command.Run()
	if err != nil {
		return output.String(), &CommandError{Operation: operation, Output: output.String(), Err: err}
	}
	return output.String(), nil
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
