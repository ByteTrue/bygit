package main

import (
	"context"
	"fmt"
	"log"

	"bygit/internal/app"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type projectWindow struct {
	controller *app.Controller
	window     *mygo.Window

	folder      string
	source      string
	destination string
	project     app.ProjectState
	hasProject  bool
	busy        bool
	status      string
	errorText   string
	showError   bool
}

func (w *projectWindow) view(c *ui.Context) {
	theme := c.Theme()
	ui.Column(c).Fill().Padding(24).Gap(18).Children(func() {
		ui.Column(c).Gap(4).Children(func() {
			ui.Text(c, "bygit").FontSize(24).Bold()
			ui.Text(c, "Open one local folder, initialize it, or clone a repository.").Wrap().TextColor(theme.TextMuted)
		})

		ui.Column(c).Gap(8).Children(func() {
			ui.Text(c, "Local folder").Bold()
			ui.TextInput(c.Key("project-folder"), &w.folder).Placeholder("/path/to/project").Label("Project folder")
			ui.Row(c).Gap(8).Children(func() {
				if ui.Button(c.Key("open"), "Open Project").Disabled(w.busy || w.folder == "").Clicked() {
					w.run("Opening Project…", w.controller.OpenProject)
				}
				if ui.PrimaryButton(c.Key("initialize"), "Initialize Git").Disabled(w.busy || w.folder == "").Clicked() {
					w.run("Initializing Git repository…", w.controller.InitializeProject)
				}
			})
		})

		ui.Column(c).Gap(8).Children(func() {
			ui.Text(c, "Clone a repository").Bold()
			ui.TextInput(c.Key("clone-source"), &w.source).Placeholder("Repository URL or local path").Label("Clone source")
			ui.TextInput(c.Key("clone-destination"), &w.destination).Placeholder("/path/to/new-project").Label("Clone destination")
			clone := ui.PrimaryButton(c.Key("clone"), "Clone and Open").Disabled(w.busy || w.source == "" || w.destination == "")
			if clone.Clicked() {
				source, destination := w.source, w.destination
				w.start("Cloning repository…", func(ctx context.Context) (app.ProjectState, error) {
					return w.controller.CloneProject(ctx, source, destination)
				})
			}
		})

		if w.status != "" {
			ui.Text(c, w.status).Wrap().TextColor(theme.TextMuted)
		}
		if w.hasProject {
			ui.Column(c).Padding(12).Gap(5).Border(1, theme.Border).Radius(6).Children(func() {
				ui.Text(c, "Current Project").Bold()
				ui.Text(c, w.project.Root).Wrap()
				if w.project.IsRepository() {
					ui.Text(c, "Git root: "+w.project.RepositoryRoot).Wrap().TextColor(theme.TextMuted)
				} else {
					ui.Text(c, "Ordinary folder; Git has not been initialized.").Wrap().TextColor(theme.TextMuted)
				}
			})
		}
		if w.errorText != "" {
			ui.Column(c).Padding(12).Gap(8).Border(1, theme.Danger).Radius(6).Children(func() {
				ui.Text(c, "Project operation failed").Bold()
				label := "Show error details"
				if w.showError {
					label = "Hide error details"
				}
				if ui.Button(c.Key("toggle-error"), label).Clicked() {
					w.showError = !w.showError
				}
				if w.showError {
					ui.Text(c, w.errorText).Wrap()
				}
			})
		}
	})
}

func (w *projectWindow) run(message string, command func(context.Context, string) (app.ProjectState, error)) {
	folder := w.folder
	w.start(message, func(ctx context.Context) (app.ProjectState, error) {
		return command(ctx, folder)
	})
}

func (w *projectWindow) start(message string, command func(context.Context) (app.ProjectState, error)) {
	if w.busy {
		return
	}
	w.busy = true
	w.status = message
	w.errorText = ""
	w.showError = false

	go func() {
		project, commandErr := command(context.Background())
		sourceControlReady := false
		if commandErr == nil && project.IsRepository() {
			_, sourceControlErr := w.controller.SourceControl(context.Background())
			sourceControlReady = sourceControlErr == nil
			if sourceControlErr != nil {
				commandErr = sourceControlErr
			}
		}
		currentProject, hasProject := w.controller.CurrentProject()

		w.window.Update(func() {
			w.busy = false
			w.project = currentProject
			w.hasProject = hasProject
			if commandErr != nil {
				w.status = "The operation did not complete."
				w.errorText = commandErr.Error()
				return
			}
			if sourceControlReady {
				w.status = fmt.Sprintf("Project opened at %s. Source Control is ready.", project.Root)
			} else {
				w.status = fmt.Sprintf("Project opened at %s.", project.Root)
			}
		})
	}()
}

func main() {
	mygo.App.WhenReady(func() {
		window := &projectWindow{controller: app.NewController()}
		window.window = mygo.NewWindow(mygo.WindowOptions{
			Title:   "bygit — Open Project",
			Width:   720,
			Height:  680,
			Content: ui.View(window.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
