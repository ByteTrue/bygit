package desktop

import (
	"context"
	"errors"
	"strings"

	"bygit/internal/app"
)

func (s *shell) showMultiDiff() {
	s.run(func() {
		if err := s.controller.ShowMultiDiff(context.Background()); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) showBlame() {
	path := s.historyPath
	s.run(func() {
		if err := s.controller.ShowBlame(context.Background(), path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) openBlameLine(index int) {
	s.run(func() {
		if err := s.controller.OpenBlameLine(context.Background(), index); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) listTags() {
	s.run(func() {
		if err := s.controller.ListTags(context.Background()); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) createTag() {
	name, target, message := s.tagName, s.tagTarget, s.tagMessage
	s.run(func() {
		if err := s.controller.CreateTag(context.Background(), name, target, message); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			s.tagName, s.tagTarget, s.tagMessage = "", "", ""
		})
	})
}

func (s *shell) openTag(name string) {
	s.run(func() {
		if err := s.controller.OpenTag(context.Background(), name); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) pushTag(name string) {
	remote := strings.TrimSpace(s.remoteName)
	if remote == "" {
		remote = "origin"
	}
	s.run(func() {
		if err := s.controller.PushTag(context.Background(), remote, name); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) pushAllTags() {
	remote := strings.TrimSpace(s.remoteName)
	if remote == "" {
		remote = "origin"
	}
	s.run(func() {
		confirmation, err := s.controller.RequestPushAllTags(context.Background(), remote)
		if errors.Is(err, app.ErrNoTagsToPush) {
			s.update(func() {})
			return
		}
		if err != nil {
			s.setError(err)
			return
		}
		confirmed, err := s.confirmPushAllTags(confirmation)
		if err != nil || !confirmed {
			s.controller.CancelPushAllTags()
			if err != nil {
				s.setError(err)
			}
			return
		}
		if err := s.controller.ConfirmPushAllTags(context.Background(), confirmation); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) deleteRemoteTag(name string) {
	remote := strings.TrimSpace(s.remoteName)
	if remote == "" {
		remote = "origin"
	}
	s.run(func() {
		confirmation, err := s.controller.RequestDeleteRemoteTag(remote, name)
		if err != nil {
			s.setError(err)
			return
		}
		confirmed, err := s.confirmRemoteTagDelete(confirmation)
		if err != nil || !confirmed {
			s.controller.CancelDeleteRemoteTag()
			if err != nil {
				s.setError(err)
			}
			return
		}
		if err := s.controller.ConfirmDeleteRemoteTag(context.Background(), confirmation); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) deleteLocalTag(name string) {
	s.run(func() {
		confirmation, err := s.controller.RequestDeleteLocalTag(name)
		if err != nil {
			s.setError(err)
			return
		}
		confirmed, err := s.confirmTagDelete(confirmation)
		if err != nil || !confirmed {
			s.controller.CancelDeleteLocalTag()
			if err != nil {
				s.setError(err)
			}
			return
		}
		if err := s.controller.ConfirmDeleteLocalTag(context.Background(), confirmation); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}
