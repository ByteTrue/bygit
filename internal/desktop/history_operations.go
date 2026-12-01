package desktop

import (
	"context"
	"fmt"

	"bygit/internal/app"
)

func (s *shell) cherryPick() {
	revision := s.cherryPickRevision
	s.run(func() {
		if err := s.controller.CherryPick(context.Background(), revision); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.cherryPickRevision = "" })
	})
}

func (s *shell) continueHistoryOperation(kind app.HistoryOperationKind) {
	s.run(func() {
		var err error
		switch kind {
		case app.OperationCherryPick:
			err = s.controller.ContinueCherryPick(context.Background())
		case app.OperationRebase:
			err = s.controller.ContinueRebase(context.Background())
		default:
			err = fmt.Errorf("continue history operation: unsupported kind %q", kind)
		}
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) skipHistoryOperation(kind app.HistoryOperationKind) {
	s.run(func() {
		var err error
		switch kind {
		case app.OperationCherryPick:
			err = s.controller.SkipCherryPick(context.Background())
		case app.OperationRebase:
			err = s.controller.SkipRebase(context.Background())
		default:
			err = fmt.Errorf("skip history operation: unsupported kind %q", kind)
		}
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) abortHistoryOperation(kind app.HistoryOperationKind) {
	s.run(func() {
		var err error
		switch kind {
		case app.OperationCherryPick:
			err = s.controller.AbortCherryPick(context.Background())
		case app.OperationRebase:
			err = s.controller.AbortRebase(context.Background())
		default:
			err = fmt.Errorf("abort history operation: unsupported kind %q", kind)
		}
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) rebase() {
	target := s.rebaseTarget
	s.run(func() {
		confirmation, err := s.controller.RequestRebase(target)
		if err != nil {
			s.setError(err)
			return
		}
		confirmed, err := s.confirmRebase(confirmation)
		if err != nil {
			s.controller.CancelRebase()
			s.setError(err)
			return
		}
		if !confirmed {
			s.controller.CancelRebase()
			return
		}
		if err := s.controller.ConfirmRebase(context.Background(), confirmation); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.rebaseTarget = "" })
	})
}
