package main

import (
	"log"
	"os"
	"path/filepath"

	"bygit/internal/app"
	"bygit/internal/shell"
	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
)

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
		controller, err := app.NewController(app.Options{
			ConfigDir: filepath.Join(configRoot, "ByGit"),
			System:    shell.System{},
		})
		if err != nil {
			log.Printf("load application preferences: %v", err)
			mygo.App.Quit()
			return
		}
		mygo.App.OnLocaleChanged(func(string) { controller.RefreshSystem() })
		mygo.Theme.OnUpdated(controller.RefreshSystem)
		mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
			{Role: mygo.RoleAppMenu}, {Role: mygo.RoleEditMenu}, {Role: mygo.RoleWindowMenu},
		}))
		shell.NewWindow(controller)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
