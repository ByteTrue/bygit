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
		controller, err := app.NewControllerWithOptions(app.Options{
			ConfigDir: filepath.Join(configRoot, "ByGit"),
			System:    desktop.System{},
			Browser:   systemBrowser{},
		})
		if err != nil {
			log.Printf("load application preferences: %v", err)
			mygo.App.Quit()
			return
		}
		shell := desktop.NewShell(controller)
		var window *mygo.Window
		installMenus := func() {
			messages := controller.Snapshot().Messages
			menu := mygo.NewMenu([]*mygo.MenuItem{
				{Role: mygo.RoleAppMenu},
				{Label: messages.File, Submenu: []*mygo.MenuItem{
					{Label: messages.OpenProject, Accelerator: "CmdOrCtrl+O", Click: func(*mygo.MenuItem, *mygo.Window) { shell.ChooseProject() }},
					{Label: messages.Save, Accelerator: "CmdOrCtrl+S", Click: func(*mygo.MenuItem, *mygo.Window) { shell.Save() }},
					{Label: messages.Preferences, Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) { shell.ExecuteCommand(app.CommandPreferences) }},
					{Role: mygo.RoleQuit},
				}},
				{Role: mygo.RoleEditMenu},
				{Label: "Search", Submenu: []*mygo.MenuItem{
					{Label: "Find in Project…", Accelerator: "CmdOrCtrl+Shift+F", Click: func(*mygo.MenuItem, *mygo.Window) { shell.ShowSearch() }},
				}},
				{Label: messages.Commands, Submenu: []*mygo.MenuItem{
					{Label: messages.Commands, Accelerator: "CmdOrCtrl+Shift+P", Click: func(*mygo.MenuItem, *mygo.Window) { shell.ExecuteCommand(app.CommandShowAll) }},
				}},
				{Role: mygo.RoleWindowMenu},
			})
			mygo.App.SetMenu(menu)
			if window != nil {
				window.SetMenu(menu)
			}
		}
		mygo.App.OnLocaleChanged(func(string) {
			shell.RefreshSystem()
			installMenus()
		})
		mygo.Theme.OnUpdated(shell.RefreshSystem)
		installMenus()
		window = mygo.NewWindow(mygo.WindowOptions{
			Title: "bygit", Width: 1200, Height: 800,
			Content: ui.View(shell.View),
		})
		shell.AttachWindow(window)
		installMenus()
		if len(os.Args) > 1 {
			shell.OpenProject(os.Args[1])
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
