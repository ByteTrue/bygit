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
		version := mygo.App.Version()
		if version == "" {
			version = app.BuildVersion
		}
		options := app.Options{
			ConfigDir: filepath.Join(configRoot, "ByGit"),
			System:    desktop.System{},
			Browser:   systemBrowser{},
			Version:   version,
		}
		windows := desktop.NewWindows(desktop.WindowsOptions{
			NewController: func() (*app.Controller, error) {
				return app.NewControllerWithOptions(options)
			},
			NewWindow: func(view func(*ui.Context)) desktop.WindowHost {
				return mygo.NewWindow(mygo.WindowOptions{
					Title: "bygit", Width: 1200, Height: 800,
					Content: ui.View(view),
				})
			},
			SetApplicationMenu: mygo.App.SetMenu,
		})
		mygo.App.OnLocaleChanged(func(string) {
			windows.RefreshAll()
		})
		mygo.Theme.OnUpdated(func() {
			windows.RefreshSystem()
		})
		projectPath := ""
		if len(os.Args) > 1 {
			projectPath = os.Args[1]
		}
		if _, err := windows.Open(projectPath); err != nil {
			log.Printf("open window: %v", err)
			mygo.App.Quit()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
