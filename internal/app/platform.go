package app

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// Platform isolates system clipboard, file-manager, and default-application integration.
type Platform interface {
	CopyText(ctx context.Context, text string) error
	Reveal(ctx context.Context, path string) error
	OpenFile(ctx context.Context, path string) error
}

type systemPlatform struct{}

func (systemPlatform) CopyText(ctx context.Context, text string) error {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		command = exec.CommandContext(ctx, "pbcopy")
	case "windows":
		command = exec.CommandContext(ctx, "clip")
	default:
		return fmt.Errorf("copy path: unsupported platform %s", runtime.GOOS)
	}
	command.Stdin = strings.NewReader(text)
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", command.String(), err, strings.TrimSpace(string(output)))
	}
	return nil
}

func (systemPlatform) OpenFile(ctx context.Context, path string) error {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		command = exec.CommandContext(ctx, "open", path)
	case "windows":
		command = exec.CommandContext(ctx, "rundll32", "url.dll,FileProtocolHandler", path)
	case "linux":
		command = exec.CommandContext(ctx, "xdg-open", path)
	default:
		return fmt.Errorf("open file: unsupported platform %s", runtime.GOOS)
	}
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", command.String(), err, strings.TrimSpace(string(output)))
	}
	return nil
}

func (systemPlatform) Reveal(ctx context.Context, path string) error {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		command = exec.CommandContext(ctx, "open", "-R", path)
	case "windows":
		command = exec.CommandContext(ctx, "explorer", "/select,"+path)
	default:
		return fmt.Errorf("reveal path: unsupported platform %s", runtime.GOOS)
	}
	output, err := command.CombinedOutput()
	if runtime.GOOS == "windows" {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) && exitError.ExitCode() == 1 {
			return nil
		}
	}
	if err != nil {
		return fmt.Errorf("%s: %w: %s", command.String(), err, strings.TrimSpace(string(output)))
	}
	return nil
}
