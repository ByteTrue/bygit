package app

import (
	"errors"
	"fmt"
	"strings"
)

// CommandID is a stable identifier; command titles are presentation text.
type CommandID string

const (
	CommandPreferences  CommandID = "preferences"
	CommandShowAll      CommandID = "show-all-commands"
	CommandCheckUpdates CommandID = "check-updates"
	CommandQuit         CommandID = "quit"
)

// Command describes a built-in command and whether it can run now.
type Command struct {
	ID             CommandID
	Title          string
	Enabled        bool
	DisabledReason string
}

// CommandEffect tells the shell which platform action a command requested.
type CommandEffect string

const (
	OpenPreferences CommandEffect = "open-preferences"
	ShowAllCommands CommandEffect = "show-all-commands"
	CheckForUpdates CommandEffect = "check-for-updates"
	QuitApplication CommandEffect = "quit-application"
)

var (
	ErrUnknownCommand  = errors.New("unknown command")
	ErrCommandDisabled = errors.New("command is disabled")
)

// Commands returns finite built-in commands matching a case-insensitive query.
func (c *Controller) Commands(query string) []Command {
	chinese := c.State().Language == SimplifiedChinese
	commands := []Command{
		{ID: CommandPreferences, Title: "Preferences", Enabled: true},
		{ID: CommandShowAll, Title: "Show All Commands", Enabled: true},
		{ID: CommandCheckUpdates, Title: "Check for Updates…", Enabled: true},
		{ID: CommandQuit, Title: "Quit", Enabled: true},
	}
	if chinese {
		commands[0].Title = "偏好设置"
		commands[1].Title = "显示所有命令"
		commands[2].Title = "检查更新…"
		commands[3].Title = "退出"
	}
	query = strings.ToLower(strings.TrimSpace(query))
	matches := make([]Command, 0, len(commands))
	for _, command := range commands {
		if strings.Contains(strings.ToLower(command.Title), query) {
			matches = append(matches, command)
		}
	}
	return matches
}

// ExecuteCommand runs an available command and returns its shell effect.
func (c *Controller) ExecuteCommand(id CommandID) (CommandEffect, error) {
	for _, command := range c.Commands("") {
		if command.ID != id {
			continue
		}
		if !command.Enabled {
			if command.DisabledReason != "" {
				return "", fmt.Errorf("%w: %s", ErrCommandDisabled, command.DisabledReason)
			}
			return "", ErrCommandDisabled
		}
		switch id {
		case CommandPreferences:
			return OpenPreferences, nil
		case CommandShowAll:
			return ShowAllCommands, nil
		case CommandCheckUpdates:
			return CheckForUpdates, nil
		case CommandQuit:
			return QuitApplication, nil
		}
	}
	return "", fmt.Errorf("%w: %s", ErrUnknownCommand, id)
}
