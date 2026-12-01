package desktop

import (
	"context"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (s *shell) createBranch() {
	name := s.branchName
	s.run(func() {
		if err := s.controller.CreateBranch(context.Background(), name); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.branchName = "" })
	})
}

func (s *shell) switchBranch(name string) {
	s.run(func() {
		if err := s.controller.SwitchBranch(context.Background(), name); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) renameCurrentBranch() {
	current := s.controller.Snapshot().CurrentBranch
	name := s.branchName
	s.run(func() {
		if err := s.controller.RenameBranch(context.Background(), current, name); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.branchName = "" })
	})
}

func (s *shell) deleteBranch(name string) {
	s.run(func() {
		confirmation, err := s.controller.RequestDeleteBranch(name)
		if err != nil {
			s.setError(err)
			return
		}
		confirmed, err := s.confirmBranchDelete(confirmation)
		if err != nil {
			s.controller.CancelDeleteBranch()
			s.setError(err)
			return
		}
		if !confirmed {
			s.controller.CancelDeleteBranch()
			return
		}
		if err := s.controller.ConfirmDeleteBranch(context.Background(), confirmation); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) showProjectHistory() {
	s.run(func() {
		if err := s.controller.ShowProjectHistory(context.Background()); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) showFileHistory() {
	path := s.historyPath
	s.run(func() {
		if err := s.controller.ShowFileHistory(context.Background(), path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) openCommitDiff(commit string) {
	s.run(func() {
		if err := s.controller.OpenCommitDiff(context.Background(), commit); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) openHistoryVersion(commit string) {
	path := s.controller.Snapshot().HistoryPath
	s.run(func() {
		if err := s.controller.OpenHistoryVersion(context.Background(), commit, path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func shortRevision(revision string) string {
	if len(revision) > 7 {
		return revision[:7]
	}
	return revision
}

func (s *shell) historyView(c *ui.Context, state app.State) {
	var title, text, key string
	if state.Version != nil {
		title = "Read-only version " + state.Version.Path + " at " + shortRevision(state.Version.Commit)
		text = state.Version.Text
		key = "version:" + state.Version.Commit + ":" + state.Version.Path
	} else if state.CommitDiff != nil {
		title = "Commit diff " + shortRevision(state.CommitDiff.Commit)
		text = state.CommitDiff.Patch
		key = "diff:" + state.CommitDiff.Commit + ":" + state.CommitDiff.Path
	} else {
		return
	}
	ui.Row(c).Height(46).Padding(6, 12).Children(func() { ui.Text(c, title).Grow(1) })
	if s.historyEditor == nil || s.historyKey != key {
		buffer := editor.NewBuffer(text)
		buffer.SetLanguage(editor.LanguageFor("history.diff"))
		buffer.MarkSaved()
		s.historyEditor = &editor.State{Buffer: buffer, ReadOnly: true, SoftWrap: true}
		s.historyKey = key
	}
	editor.View(c, s.historyEditor).Grow(1).FillWidth()
}
