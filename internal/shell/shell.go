// Package shell binds the application controller to MyGo Native UI.
package shell

import (
	"strconv"

	"bygit/internal/app"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// System is the real desktop adapter used by the application controller.
type System struct{}

func (System) Locale() string  { return mygo.App.Locale() }
func (System) DarkTheme() bool { return mygo.Theme.IsDark() }

// Shell contains only native presentation state; behavior stays in app.Controller.
type Shell struct {
	controller *app.Controller
	window     *mygo.Window
	page       app.CommandEffect
	query      string
	fontSize   string
	lineHeight string
	problem    string
}

func NewWindow(controller *app.Controller) *Shell {
	s := &Shell{controller: controller}
	s.window = mygo.NewWindow(mygo.WindowOptions{
		Title: "ByGit", Width: 760, Height: 560, MinWidth: 480, MinHeight: 360,
		Content: ui.View(s.view),
	})
	// Native window menus are used on Windows and Linux; macOS uses App.SetMenu.
	s.window.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleFileMenu}, {Role: mygo.RoleEditMenu}, {Role: mygo.RoleWindowMenu},
	}))
	return s
}

func (s *Shell) execute(id app.CommandID) {
	effect, err := s.controller.ExecuteCommand(id)
	if err != nil {
		return
	}
	switch effect {
	case app.OpenPreferences:
		preferences := s.controller.State().Preferences
		s.fontSize = strconv.Itoa(preferences.EditorFontSize)
		s.lineHeight = strconv.FormatFloat(preferences.EditorLineHeight, 'f', -1, 64)
		s.problem = ""
		s.page = effect
	case app.ShowAllCommands:
		s.query = ""
		s.page = effect
	case app.QuitApplication:
		mygo.App.Quit()
	}
}

func (s *Shell) view(c *ui.Context) {
	state := s.controller.State()
	messages := state.Messages
	if c.Shortcut(ui.Cmd, ui.KeyComma) {
		s.execute(app.CommandPreferences)
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyP) || c.Shortcut(ui.Cmd, ui.KeyK) {
		s.execute(app.CommandShowAll)
	}
	if s.page != "" && c.Shortcut(0, ui.KeyEscape) {
		s.page = ""
	}

	ui.Column(c).Padding(24).Gap(18).Fill().Children(func() {
		ui.Row(c).Gap(12).Children(func() {
			ui.Text(c, "ByGit").FontSize(24).Bold()
			ui.Box(c).Grow(1)
			ui.Button(c, messages.Commands).OnClick(func() { s.execute(app.CommandShowAll) })
			ui.Button(c, messages.Preferences).OnClick(func() { s.execute(app.CommandPreferences) })
		})
		switch s.page {
		case app.OpenPreferences:
			s.preferencesView(c, state)
		case app.ShowAllCommands:
			s.commandsView(c, state)
		default:
			ui.Text(c, messages.Preferences).FontSize(float32(state.Preferences.EditorFontSize))
		}
	})
}

func (s *Shell) preferencesView(c *ui.Context, state app.State) {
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

func (s *Shell) savePreferences() {
	messages := s.controller.State().Messages
	fontSize, fontErr := strconv.Atoi(s.fontSize)
	lineHeight, lineErr := strconv.ParseFloat(s.lineHeight, 64)
	if fontErr != nil || lineErr != nil {
		s.problem = messages.InvalidPreferences
		return
	}
	if err := s.controller.UpdatePreferences(app.Preferences{EditorFontSize: fontSize, EditorLineHeight: lineHeight}); err != nil {
		s.problem = messages.InvalidPreferences
		return
	}
	s.page = ""
}

func (s *Shell) commandsView(c *ui.Context, state app.State) {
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
