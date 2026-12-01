package desktop

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

// worktreeControls renders the collapsible worktree section inside Source
// Control. Worktrees are never merged into this window's Source Control view;
// opening one asks the application host for another independent window.
func (s *shell) worktreeControls(c *ui.Context) {
	t := c.Theme()
	messages := s.Messages()
	if !s.showWorktrees {
		return
	}
	if ui.Button(c, messages.Text(app.KeyRefreshWorktrees)).Clicked() {
		s.refreshWorktrees()
	}
	ui.TextInput(c.Key("worktree-path"), &s.worktreePath).Label(messages.Text(app.KeyWorktreePath)).Placeholder(messages.Text(app.KeyWorktreePathPlaceholder)).FillWidth()
	ui.TextInput(c.Key("worktree-branch"), &s.worktreeBranch).Label(messages.Text(app.KeyWorktreeBranch)).Placeholder(messages.Text(app.KeyWorktreeBranchPlaceholder)).FillWidth()
	ui.Row(c).Gap(6).Children(func() {
		if ui.Button(c, messages.Text(app.KeyAddWorktree)).Clicked() {
			s.addWorktree()
		}
	})
	ui.Scroll(c).Height(150).FillWidth().Children(func() {
		ui.Column(c).Gap(5).Children(func() {
			for _, worktree := range s.worktrees {
				worktree := worktree
				ui.Column(c).Gap(1).Children(func() {
					if ui.Button(c.Key("select-worktree-"+worktree.Path), fmt.Sprintf(messages.Text(app.KeyWorktreeName), worktreeLabel(worktree, messages))).FillWidth().Clicked() {
						s.selectedWorktree = worktree.Path
					}
					ui.Text(c, worktree.Path).FontSize(10).TextColor(t.TextMuted)
					ui.Text(c, worktreeStatus(worktree, messages)).FontSize(10).TextColor(t.TextMuted)
				})
			}
		})
	})
	ui.Row(c).Gap(6).Children(func() {
		if ui.Button(c, messages.Text(app.KeyOpenWorktree)).Disabled(s.selectedWorktree == "").Clicked() {
			s.openSelectedWorktree()
		}
		if ui.Button(c, messages.Text(app.KeyRemoveWorktree)).Disabled(s.selectedWorktree == "").Clicked() {
			s.removeWorktree()
		}
	})
	ui.Row(c).Gap(6).Children(func() {
		if ui.Button(c, messages.Text(app.KeyForceRemoveWorktree)).Disabled(s.selectedWorktree == "").Clicked() {
			s.forceRemoveWorktree()
		}
		if ui.Button(c, messages.Text(app.KeyMigrateChangesToTarget)).Disabled(s.selectedWorktree == "").Clicked() {
			s.migrateWorktreeChanges()
		}
	})
}

func worktreeLabel(worktree app.Worktree, messages app.Messages) string {
	if worktree.Branch != "" {
		return worktree.Branch
	}
	if worktree.Detached {
		return fmt.Sprintf(messages.Text(app.KeyDetachedWorktree), shortRevision(worktree.Head))
	}
	return filepath.Base(worktree.Path)
}

func worktreeStatus(worktree app.Worktree, messages app.Messages) string {
	var parts []string
	if worktree.Current {
		parts = append(parts, messages.Text(app.KeyWorktreeCurrent))
	}
	if worktree.Main {
		parts = append(parts, messages.Text(app.KeyWorktreeMain))
	}
	if worktree.Detached {
		parts = append(parts, messages.Text(app.KeyWorktreeDetached))
	}
	if worktree.Locked {
		status := messages.Text(app.KeyLocked)
		if worktree.LockReason != "" {
			status = fmt.Sprintf(messages.Text(app.KeyLockedReason), worktree.LockReason)
		}
		parts = append(parts, status)
	}
	if worktree.Prunable {
		parts = append(parts, messages.Text(app.KeyPrunable))
	}
	if worktree.Missing {
		parts = append(parts, messages.Text(app.KeyMissing))
	}
	if worktree.Dirty {
		parts = append(parts, messages.Text(app.KeyUncommittedChanges))
	}
	if worktree.StatusError != "" {
		parts = append(parts, messages.Text(app.KeyStatusError))
	}
	if len(parts) == 0 {
		parts = append(parts, messages.Text(app.KeyClean))
	}
	return strings.Join(parts, " · ")
}

func (s *shell) refreshWorktrees() {
	s.run(func() {
		if !s.controller.Snapshot().IsRepository {
			return
		}
		worktrees, err := s.controller.ListWorktrees(context.Background())
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			s.worktrees = worktrees
			selected := false
			for _, worktree := range worktrees {
				if worktree.Path == s.selectedWorktree {
					selected = true
				}
			}
			if !selected {
				s.selectedWorktree = ""
			}
		})
	})
}

func (s *shell) addWorktree() {
	path := s.worktreePath
	branch := s.worktreeBranch
	s.run(func() {
		worktree, err := s.controller.AddWorktree(context.Background(), path, branch)
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			s.worktreePath = ""
			s.worktreeBranch = ""
			s.selectedWorktree = worktree.Path
			if s.projectWindowOpener == nil {
				s.err = s.Messages().Text(app.KeyOpenWorktreeUnavailable)
				return
			}
			s.projectWindowOpener(worktree.Path)
		})
		s.refreshWorktrees()
	})
}

func (s *shell) openSelectedWorktree() {
	if s.selectedWorktree == "" {
		return
	}
	if s.projectWindowOpener == nil {
		s.setError(errors.New(s.Messages().Text(app.KeyOpenWorktreeUnavailable)))
		return
	}
	s.projectWindowOpener(s.selectedWorktree)
}

func (s *shell) removeWorktree() {
	path := s.selectedWorktree
	if path == "" {
		return
	}
	s.run(func() {
		confirmation, err := s.controller.RequestRemoveWorktree(context.Background(), path)
		if err != nil {
			s.setError(err)
			return
		}
		confirmed, err := s.confirmWorktreeRemove(confirmation)
		if err != nil {
			s.controller.CancelRemoveWorktree()
			s.setError(err)
			return
		}
		if !confirmed {
			s.controller.CancelRemoveWorktree()
			return
		}
		if err := s.controller.ConfirmRemoveWorktree(context.Background(), confirmation); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.selectedWorktree = "" })
		s.refreshWorktrees()
	})
}

func (s *shell) forceRemoveWorktree() {
	path := s.selectedWorktree
	if path == "" {
		return
	}
	s.run(func() {
		confirmation, err := s.controller.RequestForceRemoveWorktree(context.Background(), path)
		if err != nil {
			s.setError(err)
			return
		}
		confirmed, err := s.confirmWorktreeForceRemove(confirmation)
		if err != nil || !confirmed {
			s.controller.CancelRemoveWorktree()
			if err != nil {
				s.setError(err)
			}
			return
		}
		confirmed, err = s.confirmWorktreeForceRemoveFinal(confirmation)
		if err != nil || !confirmed {
			s.controller.CancelRemoveWorktree()
			if err != nil {
				s.setError(err)
			}
			return
		}
		if err := s.controller.ConfirmRemoveWorktree(context.Background(), confirmation); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.selectedWorktree = "" })
		s.refreshWorktrees()
	})
}

func (s *shell) migrateWorktreeChanges() {
	target := s.selectedWorktree
	if target == "" {
		return
	}
	s.run(func() {
		confirmation, err := s.controller.RequestMigrateWorktreeChanges(context.Background(), target)
		if err != nil {
			s.setError(err)
			return
		}
		confirmed, err := s.confirmWorktreeMigration(confirmation)
		if err != nil || !confirmed {
			s.controller.CancelMigrateWorktreeChanges()
			if err != nil {
				s.setError(err)
			}
			return
		}
		if err := s.controller.ConfirmMigrateWorktreeChanges(context.Background(), confirmation); err != nil {
			s.setError(err)
			return
		}
		s.refreshWorktrees()
	})
}

func (s *shell) resetWorktrees() {
	s.showWorktrees = false
	s.worktrees = nil
	s.selectedWorktree = ""
	s.worktreePath = ""
	s.worktreeBranch = ""
}
