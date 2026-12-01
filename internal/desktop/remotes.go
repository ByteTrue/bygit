package desktop

import (
	"context"
	"fmt"
	"strings"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func (s *shell) remoteControls(c *ui.Context, state app.State) {
	t := c.Theme()
	current := state.CurrentBranch
	upstream := currentUpstream(state)
	messages := state.Messages
	if current != "" {
		if upstream == "" {
			ui.Text(c, fmt.Sprintf(messages.Text(app.KeyNoUpstream), current)).FontSize(10).TextColor(t.TextMuted)
		} else {
			ui.Text(c, fmt.Sprintf(messages.Text(app.KeyUpstream), upstream)).FontSize(10).TextColor(t.TextMuted)
		}
	}
	if !s.remotesExpanded {
		return
	}
	ui.TextInput(c.Key("remote-name"), &s.remoteName).Label(messages.Text(app.KeyRemoteName)).Placeholder("origin").FillWidth()
	ui.TextInput(c.Key("remote-url"), &s.remoteURL).Label(messages.Text(app.KeyRemoteURL)).Placeholder(messages.Text(app.KeyRemoteURLPlaceholder)).FillWidth()
	if ui.Button(c, messages.Text(app.KeyAddRemote)).Clicked() {
		s.addRemote()
	}
	if len(state.Remotes) > 0 {
		if ui.Button(c, messages.Text(app.KeyFetchAll)).Clicked() {
			s.fetchAll()
		}
	}
	for _, remote := range state.Remotes {
		remote := remote
		ui.Text(c, remote.Name).Bold()
		ui.Text(c, remote.URL).FontSize(10)
		ui.Row(c).Gap(4).Children(func() {
			if ui.Button(c, fmt.Sprintf(messages.Text(app.KeyFetchName), remote.Name)).Clicked() {
				s.fetchRemote(remote.Name)
			}
			if ui.Button(c, fmt.Sprintf(messages.Text(app.KeySetURLName), remote.Name)).Clicked() {
				s.setRemoteURL(remote.Name)
			}
		})
		ui.Row(c).Gap(4).Children(func() {
			if ui.Button(c, fmt.Sprintf(messages.Text(app.KeyFetchPruneName), remote.Name)).Clicked() {
				s.fetchPrune(remote.Name)
			}
		})
		ui.Row(c).Gap(4).Children(func() {
			if ui.Button(c, fmt.Sprintf(messages.Text(app.KeyRenameName), remote.Name)).Clicked() {
				s.renameRemote(remote.Name)
			}
			if ui.Button(c, fmt.Sprintf(messages.Text(app.KeyRemoveName), remote.Name)).Clicked() {
				s.removeRemote(remote.Name)
			}
		})
	}
	ui.Text(c, messages.Text(app.KeyRemoteBranches)).Bold()
	for _, branch := range state.RemoteBranches {
		branch := branch
		ui.Row(c).Gap(4).Children(func() {
			ui.Text(c, branch.Remote+"/"+branch.Name).FontSize(10)
			if ui.Button(c.Key("delete-remote-branch-"+branch.Remote+"/"+branch.Name), fmt.Sprintf(messages.Text(app.KeyDeleteRemoteBranchName), branch.Remote, branch.Name)).Clicked() {
				s.deleteRemoteBranch(branch.Remote, branch.Name)
			}
		})
	}
	ui.TextInput(c.Key("remote-branch"), &s.remoteBranch).Label(messages.Text(app.KeyRemoteBranch)).Placeholder(messages.Text(app.KeyCurrentBranchPlaceholder)).FillWidth()
	ui.Checkbox(c, &s.remoteSetUpstream, messages.Text(app.KeySetUpstream))
	ui.Checkbox(c, &s.remoteForceWithLease, messages.Text(app.KeyForceWithLease))
	ui.Checkbox(c, &s.remoteFollowTags, messages.Text(app.KeyFollowTags))
	ui.Text(c, messages.Text(app.KeyAnnotatedTagsHint)).FontSize(10).TextColor(t.TextMuted)
	ui.Row(c).Gap(6).Children(func() {
		if ui.Button(c, messages.Text(app.KeyPull)).Clicked() {
			s.pullRemote()
		}
		if ui.Button(c, messages.Text(app.KeyPullRebase)).Clicked() {
			s.pullRebase()
		}
		if ui.Button(c, messages.Text(app.KeyPush)).Clicked() {
			s.pushRemote()
		}
	})
	ui.Row(c).Gap(6).Children(func() {
		if ui.Button(c, messages.Text(app.KeyForcePush)).Clicked() {
			s.forcePushRemote()
		}
		if ui.Button(c, messages.Text(app.KeySync)).Clicked() {
			s.syncRemote()
		}
		if ui.Button(c, messages.Text(app.KeySyncRebase)).Clicked() {
			s.syncRebase()
		}
	})
	if upstream == "" {
		if ui.Button(c, messages.Text(app.KeyPublishBranch)).Clicked() {
			s.publishBranch()
		}
	}
	if state.RemoteOperation != nil && state.RemoteOperation.Running {
		ui.Text(c, state.RemoteOperation.Progress)
		if ui.Button(c, messages.Text(app.KeyCancelRemoteOperation)).Clicked() {
			s.controller.CancelRemoteOperation()
		}
	}
}

func currentUpstream(state app.State) string {
	for _, branch := range state.Branches {
		if branch.Name == state.CurrentBranch {
			return branch.Upstream
		}
	}
	return ""
}

func remoteChangeMessage(change app.RemoteChange, messages app.Messages) string {
	switch change.Kind {
	case app.RemoteChangeSetURL:
		return fmt.Sprintf(messages.Text(app.KeyChangeRemoteURL), change.Name)
	case app.RemoteChangeRename:
		return fmt.Sprintf(messages.Text(app.KeyRenameRemoteTo), change.Name, change.NewName)
	case app.RemoteChangeRemove:
		return fmt.Sprintf(messages.Text(app.KeyRemoveRemoteName), change.Name)
	default:
		return messages.Text(app.KeyChangeRemoteConfiguration)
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

func (s *shell) applyRemoteChange(kind app.RemoteChangeKind, name, newName, url string) {
	s.run(func() {
		change, err := s.controller.RequestRemoteChange(context.Background(), kind, name, newName, url)
		if err != nil {
			s.setError(err)
			return
		}
		confirmed, err := s.confirmRemoteChange(change)
		if err != nil {
			s.controller.CancelRemoteChange()
			s.setError(err)
			return
		}
		if !confirmed {
			s.controller.CancelRemoteChange()
			return
		}
		if err := s.controller.ConfirmRemoteChange(context.Background(), change); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) setRemoteURL(name string) {
	s.applyRemoteChange(app.RemoteChangeSetURL, name, "", s.remoteURL)
}

func (s *shell) renameRemote(name string) {
	s.applyRemoteChange(app.RemoteChangeRename, name, s.remoteName, "")
}

func (s *shell) removeRemote(name string) {
	s.applyRemoteChange(app.RemoteChangeRemove, name, "", "")
}

func (s *shell) deleteRemoteBranch(remote, branch string) {
	s.run(func() {
		confirmation, err := s.controller.RequestDeleteRemoteBranch(context.Background(), remote, branch)
		if err != nil {
			s.setError(err)
			return
		}
		confirmed, err := s.confirmRemoteBranchDelete(confirmation)
		if err != nil {
			s.controller.CancelDeleteRemoteBranch()
			s.setError(err)
			return
		}
		if !confirmed {
			s.controller.CancelDeleteRemoteBranch()
			return
		}
		if err := s.controller.ConfirmDeleteRemoteBranch(context.Background(), confirmation); err != nil {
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

func (s *shell) fetchAll() {
	s.run(func() {
		if err := s.controller.FetchAll(context.Background()); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) fetchPrune(name string) {
	s.run(func() {
		if err := s.controller.FetchPrune(context.Background(), name); err != nil {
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

func (s *shell) pullRebase() {
	s.run(func() {
		if err := s.controller.PullRebase(context.Background()); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) syncRemote() {
	s.run(func() {
		if err := s.controller.Sync(context.Background()); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) syncRebase() {
	s.run(func() {
		if err := s.controller.SyncRebase(context.Background()); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) publishBranch() {
	options := app.PushOptions{Remote: s.remoteName, Branch: s.remoteBranch, SetUpstream: true, FollowTags: s.remoteFollowTags}
	s.run(func() {
		if err := s.controller.Push(context.Background(), options); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.remoteSetUpstream = false })
	})
}

func (s *shell) pushRemote() {
	options := app.PushOptions{
		Remote: s.remoteName, Branch: s.remoteBranch,
		SetUpstream: s.remoteSetUpstream, ForceWithLease: s.remoteForceWithLease, FollowTags: s.remoteFollowTags,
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
						remote = candidate.UpstreamRemote
						if remote == "" {
							remote, _, _ = strings.Cut(candidate.Upstream, "/")
						}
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

func (s *shell) forcePushRemote() {
	options := app.PushOptions{Remote: s.remoteName, Branch: s.remoteBranch}
	s.run(func() {
		confirmation, err := s.controller.RequestForcePush(context.Background(), options.Remote, options.Branch)
		if err != nil {
			s.setError(err)
			return
		}
		confirmed, err := s.confirmPlainForcePush(confirmation)
		if err != nil {
			s.controller.CancelForcePush()
			s.setError(err)
			return
		}
		if !confirmed {
			s.controller.CancelForcePush()
			s.update(func() {})
			return
		}
		if err := s.controller.ConfirmForcePush(context.Background(), confirmation); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}
