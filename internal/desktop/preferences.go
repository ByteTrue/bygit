package desktop

import (
	"context"
	"strconv"

	"bygit/internal/app"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (s *shell) commandButtons(c *ui.Context, messages app.Messages) {
	ui.Row(c).Padding(6, 12).Gap(10).Children(func() {
		ui.Box(c).Grow(1)
		ui.Button(c, messages.Commands).OnClick(func() { s.execute(app.CommandShowAll) })
		ui.Button(c, messages.Preferences).OnClick(func() { s.execute(app.CommandPreferences) })
	})
}

// ExecuteCommand lets native menus use the same command path as the palette.
func (s *shell) ExecuteCommand(id app.CommandID) { s.execute(id) }

// RefreshSystem refreshes controller state and invalidates the native view.
func (s *shell) RefreshSystem() {
	s.controller.RefreshSystem()
	s.update(func() {})
}

func (s *shell) execute(id app.CommandID) {
	effect, err := s.controller.ExecuteCommand(id)
	if err != nil {
		return
	}
	switch effect {
	case app.OpenPreferences:
		preferences := s.controller.Snapshot().Preferences
		s.fontSize = strconv.Itoa(preferences.EditorFontSize)
		s.lineHeight = strconv.FormatFloat(preferences.EditorLineHeight, 'f', -1, 64)
		s.problem = ""
		s.page = effect
	case app.ShowAllCommands:
		s.query = ""
		s.page = effect
	case app.CheckForUpdates:
		s.page = ""
		s.run(func() {
			_ = s.controller.CheckForUpdates(context.Background())
			s.update(func() {})
		})
	case app.QuitApplication:
		mygo.App.Quit()
	}
}

func (s *shell) preferencesView(c *ui.Context, state app.State) {
	messages := state.Messages
	ui.Column(c).Gap(14).Width(420).Children(func() {
		ui.Text(c, messages.EditorTypography).FontSize(20).Bold()
		ui.Text(c, messages.EditorFontSize)
		ui.TextInput(c, &s.fontSize).Label(messages.EditorFontSize).Keyboard(ui.KeyboardNumber)
		ui.Text(c, messages.EditorLineHeight)
		ui.TextInput(c, &s.lineHeight).Label(messages.EditorLineHeight).Keyboard(ui.KeyboardDecimal)
		if s.problem != "" {
			ui.Text(c, s.problem).TextColor(c.Theme().Danger)
		}
		ui.Row(c).Gap(10).Children(func() {
			ui.PrimaryButton(c, messages.Save).OnClick(s.savePreferences)
			ui.Button(c, messages.Cancel).OnClick(func() { s.page = "" })
		})
	})
}

func (s *shell) savePreferences() {
	messages := s.controller.Snapshot().Messages
	fontSize, fontErr := strconv.Atoi(s.fontSize)
	lineHeight, lineErr := strconv.ParseFloat(s.lineHeight, 64)
	if fontErr != nil || lineErr != nil {
		s.problem = messages.InvalidPreferences
		return
	}
	if err := s.controller.UpdatePreferences(app.Preferences{
		EditorFontSize: fontSize, EditorLineHeight: lineHeight,
	}); err != nil {
		s.problem = messages.InvalidPreferences
		return
	}
	s.page = ""
}

func (s *shell) commandsView(c *ui.Context, state app.State) {
	messages := state.Messages
	commands := s.controller.Commands(s.query)
	ui.Column(c).Gap(10).FillWidth().Children(func() {
		ui.Text(c, messages.Commands).FontSize(20).Bold()
		search := ui.SearchField(c, &s.query).Label(messages.SearchCommands).Placeholder(messages.SearchCommands)
		search.OnSubmit(func() {
			if len(commands) != 0 && commands[0].Enabled {
				s.execute(commands[0].ID)
			}
		})
		if len(commands) == 0 {
			ui.Text(c, messages.NoCommands)
		}
		for _, command := range commands {
			command := command
			ui.Row(c).Gap(12).Children(func() {
				ui.Button(c, command.Title).Disabled(!command.Enabled).OnClick(func() { s.execute(command.ID) })
				if !command.Enabled && command.DisabledReason != "" {
					ui.Text(c, command.DisabledReason).TextColor(c.Theme().TextMuted)
				}
			})
		}
		ui.Button(c, messages.Close).OnClick(func() { s.page = "" })
	})
}
