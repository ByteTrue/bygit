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
		ui.Button(c, messages.Text(app.KeyCommands)).OnClick(func() { s.execute(app.CommandShowAll) })
		ui.Button(c, messages.Text(app.KeyPreferences)).OnClick(func() { s.execute(app.CommandPreferences) })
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
		ui.Text(c, messages.Text(app.KeyEditorTypography)).FontSize(20).Bold()
		ui.Text(c, messages.Text(app.KeyEditorFontSize))
		ui.TextInput(c, &s.fontSize).Label(messages.Text(app.KeyEditorFontSize)).Keyboard(ui.KeyboardNumber)
		ui.Text(c, messages.Text(app.KeyEditorLineHeight))
		ui.TextInput(c, &s.lineHeight).Label(messages.Text(app.KeyEditorLineHeight)).Keyboard(ui.KeyboardDecimal)
		if s.problem != "" {
			ui.Text(c, s.problem).TextColor(c.Theme().Danger)
		}
		ui.Row(c).Gap(10).Children(func() {
			ui.PrimaryButton(c, messages.Text(app.KeySave)).OnClick(s.savePreferences)
			ui.Button(c, messages.Text(app.KeyCancel)).OnClick(func() { s.page = "" })
		})
	})
}

func (s *shell) savePreferences() {
	messages := s.controller.Snapshot().Messages
	fontSize, fontErr := strconv.Atoi(s.fontSize)
	lineHeight, lineErr := strconv.ParseFloat(s.lineHeight, 64)
	if fontErr != nil || lineErr != nil {
		s.problem = messages.Text(app.KeyInvalidPreferences)
		return
	}
	if err := s.controller.UpdatePreferences(app.Preferences{
		EditorFontSize: fontSize, EditorLineHeight: lineHeight,
	}); err != nil {
		s.problem = messages.Text(app.KeyInvalidPreferences)
		return
	}
	s.page = ""
}

func (s *shell) commandsView(c *ui.Context, state app.State) {
	messages := state.Messages
	commands := s.controller.Commands(s.query)
	ui.Column(c).Gap(10).FillWidth().Children(func() {
		ui.Text(c, messages.Text(app.KeyCommands)).FontSize(20).Bold()
		search := ui.SearchField(c, &s.query).Label(messages.Text(app.KeySearchCommands)).Placeholder(messages.Text(app.KeySearchCommands))
		search.OnSubmit(func() {
			if len(commands) != 0 && commands[0].Enabled {
				s.execute(commands[0].ID)
			}
		})
		if len(commands) == 0 {
			ui.Text(c, messages.Text(app.KeyNoCommands))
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
		ui.Button(c, messages.Text(app.KeyClose)).OnClick(func() { s.page = "" })
	})
}
