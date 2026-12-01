package desktop

import (
	"context"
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
	if !s.showWorktrees {
		return
	}
	if ui.Button(c, "Refresh Worktrees").Clicked() {
		s.refreshWorktrees()
	}
	ui.TextInput(c.Key("worktree-path"), &s.worktreePath).Label("Worktree path").Placeholder("Absolute path outside this Project").FillWidth()
	ui.TextInput(c.Key("worktree-branch"), &s.worktreeBranch).Label("Worktree branch").Placeholder("Existing local branch").FillWidth()
	ui.Row(c).Gap(6).Children(func() {
		if ui.Button(c, "Add Worktree").Clicked() {
			s.addWorktree()
		}
	})
	ui.Scroll(c).Height(150).FillWidth().Children(func() {
		ui.Column(c).Gap(5).Children(func() {
			for _, worktree := range s.worktrees {
				worktree := worktree
				ui.Column(c).Gap(1).Children(func() {
					if ui.Button(c.Key("select-worktree-"+worktree.Path), "Worktree "+worktreeLabel(worktree)).FillWidth().Clicked() {
						s.selectedWorktree = worktree.Path
					}
					ui.Text(c, worktree.Path).FontSize(10).TextColor(t.TextMuted)
					ui.Text(c, worktreeStatus(worktree)).FontSize(10).TextColor(t.TextMuted)
				})
			}
		})
	})
	ui.Row(c).Gap(6).Children(func() {
		if ui.Button(c, "Open Worktree").Disabled(s.selectedWorktree == "").Clicked() {
			s.openSelectedWorktree()
		}
		if ui.Button(c, "Remove Worktree").Disabled(s.selectedWorktree == "").Clicked() {
			s.removeWorktree()
		}
	})
	ui.Row(c).Gap(6).Children(func() {
		if ui.Button(c, "Force Remove Worktree").Disabled(s.selectedWorktree == "").Clicked() {
			s.forceRemoveWorktree()
		}
		if ui.Button(c, "Migrate Changes to Target").Disabled(s.selectedWorktree == "").Clicked() {
			s.migrateWorktreeChanges()
		}
	})
}

func worktreeLabel(worktree app.Worktree) string {
	if worktree.Branch != "" {
		return worktree.Branch
	}
	if worktree.Detached {
		return "(detached " + shortRevision(worktree.Head) + ")"
	}
	return filepath.Base(worktree.Path)
}

func worktreeStatus(worktree app.Worktree) string {
	var parts []string
	if worktree.Current {
		parts = append(parts, "current")
	}
	if worktree.Main {
		parts = append(parts, "main")
	}
	if worktree.Detached {
		parts = append(parts, "detached")
	}
	if worktree.Locked {
		status := "locked"
		if worktree.LockReason != "" {
			status += ": " + worktree.LockReason
		}
		parts = append(parts, status)
	}
	if worktree.Prunable {
		parts = append(parts, "prunable")
	}
	if worktree.Missing {
		parts = append(parts, "missing")
	}
	if worktree.Dirty {
		parts = append(parts, "uncommitted changes")
	}
	if worktree.StatusError != "" {
		parts = append(parts, "status error")
	}
	if len(parts) == 0 {
		parts = append(parts, "clean")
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
				s.err = "Open worktree: Project window support is unavailable"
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
		s.setError(fmt.Errorf("open worktree: Project window support is unavailable"))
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
