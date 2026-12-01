package main

import (
	"log"
	"os"
	"path/filepath"

	"bygit/internal/app"
	"bygit/internal/desktop"
	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

type systemBrowser struct{}

func (systemBrowser) OpenURL(url string) error {
	return mygo.Shell.OpenExternal(url)
}

// windowShell is the part of a Project window the application menu drives.
// Every window owns one Controller and therefore exactly one root Project.
type windowShell interface {
	ChooseProject()
	OpenProject(string)
	Save()
	ShowSearch()
	ExecuteCommand(app.CommandID)
	RefreshSystem()
	SetOpenProjectWindow(func(string))
	Messages() app.Messages
}

func main() {
	mygo.App.SetLanguages("en", "zh-Hans")
	mygo.App.WhenReady(func() {
		mygo.Theme.SetSource(mygo.ThemeSystem)
		configRoot, err := os.UserConfigDir()
		if err != nil {
			log.Printf("locate application preferences: %v", err)
			mygo.App.Quit()
			return
		}
		options := app.Options{
			ConfigDir: filepath.Join(configRoot, "ByGit"),
			System:    desktop.System{},
			Browser:   systemBrowser{},
		}

		windows := make(map[*mygo.Window]windowShell)
		var active windowShell
		var lastMessages app.Messages

		installMenus := func() {
			messages := lastMessages
			if active != nil {
				messages = active.Messages()
				lastMessages = messages
			}
			withShell := func(run func(windowShell)) func(*mygo.MenuItem, *mygo.Window) {
				return func(_ *mygo.MenuItem, window *mygo.Window) {
					shell := windows[window]
					if shell == nil {
						shell = active
					}
					if shell != nil {
						run(shell)
					}
				}
			}
			menu := mygo.NewMenu([]*mygo.MenuItem{
				{Role: mygo.RoleAppMenu},
				{Label: messages.File, Submenu: []*mygo.MenuItem{
					{Label: messages.OpenProject, Accelerator: "CmdOrCtrl+O", Click: withShell(func(shell windowShell) { shell.ChooseProject() })},
					{Label: messages.Save, Accelerator: "CmdOrCtrl+S", Click: withShell(func(shell windowShell) { shell.Save() })},
					{Label: messages.Preferences, Accelerator: "CmdOrCtrl+,", Click: withShell(func(shell windowShell) { shell.ExecuteCommand(app.CommandPreferences) })},
					{Role: mygo.RoleQuit},
				}},
				{Role: mygo.RoleEditMenu},
				{Label: "Search", Submenu: []*mygo.MenuItem{
					{Label: "Find in Project…", Accelerator: "CmdOrCtrl+Shift+F", Click: withShell(func(shell windowShell) { shell.ShowSearch() })},
				}},
				{Label: messages.Commands, Submenu: []*mygo.MenuItem{
					{Label: messages.Commands, Accelerator: "CmdOrCtrl+Shift+P", Click: withShell(func(shell windowShell) { shell.ExecuteCommand(app.CommandShowAll) })},
				}},
				{Role: mygo.RoleWindowMenu},
			})
			mygo.App.SetMenu(menu)
			for window := range windows {
				window.SetMenu(menu)
			}
		}

		var openWindow func(string)
		openWindow = func(path string) {
			controller, err := app.NewControllerWithOptions(options)
			if err != nil {
				log.Printf("load application preferences: %v", err)
				if len(windows) == 0 {
					mygo.App.Quit()
				}
				return
			}
			shell := desktop.NewShell(controller)
			window := mygo.NewWindow(mygo.WindowOptions{
				Title: "bygit", Width: 1200, Height: 800,
				Content: ui.View(shell.View),
			})
			shell.AttachWindow(window)
			shell.SetOpenProjectWindow(openWindow)
			windows[window] = shell
			active = shell
			window.OnFocus(func() {
				active = shell
				installMenus()
			})
			window.OnClosed(func() {
				delete(windows, window)
				if active == shell {
					active = nil
				}
				if err := controller.Close(); err != nil {
					log.Printf("close Project: %v", err)
				}
				installMenus()
			})
			installMenus()
			if path != "" {
				shell.OpenProject(path)
			}
		}

		mygo.App.OnLocaleChanged(func(string) {
			for _, shell := range windows {
				shell.RefreshSystem()
			}
			installMenus()
		})
		mygo.Theme.OnUpdated(func() {
			for _, shell := range windows {
				shell.RefreshSystem()
			}
		})
		if len(os.Args) > 1 {
			openWindow(os.Args[1])
		} else {
			openWindow("")
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
