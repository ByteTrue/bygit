package desktop

import (
	"context"
	"strings"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func (s *shell) remoteControls(c *ui.Context, state app.State) {
	if ui.Button(c, "Remotes").Clicked() {
		s.remotesExpanded = !s.remotesExpanded
	}
	if !s.remotesExpanded {
		return
	}
	ui.TextInput(c.Key("remote-name"), &s.remoteName).Label("Remote name").Placeholder("origin").FillWidth()
	ui.TextInput(c.Key("remote-url"), &s.remoteURL).Label("Remote URL").Placeholder("https://… or ../remote.git").FillWidth()
	if ui.Button(c, "Add Remote").Clicked() {
		s.addRemote()
	}
	for _, remote := range state.Remotes {
		remote := remote
		ui.Text(c, remote.Name).Bold()
		ui.Text(c, remote.URL).FontSize(10)
		ui.Row(c).Gap(4).Children(func() {
			if ui.Button(c, "Fetch "+remote.Name).Clicked() {
				s.fetchRemote(remote.Name)
			}
			if ui.Button(c, "Set URL "+remote.Name).Clicked() {
				s.setRemoteURL(remote.Name)
			}
		})
		ui.Row(c).Gap(4).Children(func() {
			if ui.Button(c, "Rename "+remote.Name).Clicked() {
				s.renameRemote(remote.Name)
			}
			if ui.Button(c, "Remove "+remote.Name).Clicked() {
				s.removeRemote(remote.Name)
			}
		})
	}
	ui.TextInput(c.Key("remote-branch"), &s.remoteBranch).Label("Remote branch").Placeholder("Current branch").FillWidth()
	ui.Checkbox(c, &s.remoteSetUpstream, "Set upstream")
	ui.Checkbox(c, &s.remoteForceWithLease, "Force with lease")
	ui.Row(c).Gap(6).Children(func() {
		if ui.Button(c, "Pull").Clicked() {
			s.pullRemote()
		}
		if ui.Button(c, "Push").Clicked() {
			s.pushRemote()
		}
	})
	if state.RemoteOperation != nil && state.RemoteOperation.Running {
		ui.Text(c, state.RemoteOperation.Progress)
		if ui.Button(c, "Cancel Remote Operation").Clicked() {
			s.controller.CancelRemoteOperation()
		}
	}
}

func (s *shell) addRemote() {
	name, url := s.remoteName, s.remoteURL
	s.run(func() {
		if err := s.controller.AddRemote(context.Background(), name, url); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.remoteName, s.remoteURL = "", "" })
	})
}

func (s *shell) setRemoteURL(name string) {
	url := s.remoteURL
	s.run(func() {
		if err := s.controller.SetRemoteURL(context.Background(), name, url); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) renameRemote(name string) {
	newName := s.remoteName
	s.run(func() {
		if err := s.controller.RenameRemote(context.Background(), name, newName); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.remoteName = "" })
	})
}

func (s *shell) removeRemote(name string) {
	s.run(func() {
		if err := s.controller.RemoveRemote(context.Background(), name); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) fetchRemote(name string) {
	s.run(func() {
		if err := s.controller.Fetch(context.Background(), name); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) pullRemote() {
	s.run(func() {
		if err := s.controller.Pull(context.Background()); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) pushRemote() {
	options := app.PushOptions{
		Remote: s.remoteName, Branch: s.remoteBranch,
		SetUpstream: s.remoteSetUpstream, ForceWithLease: s.remoteForceWithLease,
	}
	s.run(func() {
		if options.ForceWithLease {
			remote, branch := options.Remote, options.Branch
			state := s.controller.Snapshot()
			if branch == "" {
				branch = state.CurrentBranch
			}
			if remote == "" {
				for _, candidate := range state.Branches {
					if candidate.Name == state.CurrentBranch {
						remote, _, _ = strings.Cut(candidate.Upstream, "/")
					}
				}
			}
			confirmed, err := s.confirmForcePush(remote, branch)
			if err != nil {
				s.setError(err)
				return
			}
			if !confirmed {
				s.update(func() {})
				return
			}
		}
		if err := s.controller.Push(context.Background(), options); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.remoteForceWithLease = false })
	})
}
