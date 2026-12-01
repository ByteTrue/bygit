package main

import (
	"log"
	"os"

	"bygit/internal/app"
	"bygit/internal/desktop"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	controller := app.NewController()
	shell := desktop.NewShell(controller)
	mygo.App.WhenReady(func() {
		mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
			{Role: mygo.RoleAppMenu},
			{Label: "File", Submenu: []*mygo.MenuItem{
				{Label: "Open Project…", Accelerator: "CmdOrCtrl+O", Click: func(*mygo.MenuItem, *mygo.Window) { shell.ChooseProject() }},
				{Label: "Save", Accelerator: "CmdOrCtrl+S", Click: func(*mygo.MenuItem, *mygo.Window) { shell.Save() }},
			}},
			{Role: mygo.RoleEditMenu},
			{Label: "Search", Submenu: []*mygo.MenuItem{
				{Label: "Find in Project…", Accelerator: "CmdOrCtrl+Shift+F", Click: func(*mygo.MenuItem, *mygo.Window) { shell.ShowSearch() }},
			}},
			{Role: mygo.RoleWindowMenu},
		}))
		window := mygo.NewWindow(mygo.WindowOptions{
			Title:   "bygit",
			Width:   1200,
			Height:  800,
			Content: ui.View(shell.View),
		})
		shell.AttachWindow(window)
		if len(os.Args) > 1 {
			shell.OpenProject(os.Args[1])
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
