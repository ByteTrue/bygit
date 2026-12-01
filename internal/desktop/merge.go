package desktop

import (
	"context"

	"bygit/internal/app"
)

func (s *shell) merge() {
	revision := s.mergeRevision
	options := app.MergeOptions{
		FastForwardOnly: s.mergeFFOnly,
		NoFastForward:   s.mergeNoFF,
		Squash:          s.mergeSquash,
		NoVerify:        s.mergeNoVerify,
	}
	s.mergeRunning = true
	s.run(func() {
		err := s.controller.Merge(context.Background(), revision, options)
		s.update(func() {
			s.mergeRunning = false
			if err == nil {
				s.mergeRevision = ""
				s.mergeVisible = false
				s.err = ""
			}
		})
		if err != nil {
			s.setError(err)
		}
	})
}

func (s *shell) continueMerge() {
	s.mergeRunning = true
	s.run(func() {
		err := s.controller.ContinueMerge(context.Background())
		s.update(func() {
			s.mergeRunning = false
			if err == nil {
				s.mergeRevision = ""
				s.mergeVisible = false
				s.err = ""
			}
		})
		if err != nil {
			s.setError(err)
		}
	})
}

func (s *shell) abortMerge() {
	s.mergeRunning = true
	s.run(func() {
		err := s.controller.AbortMerge(context.Background())
		s.update(func() {
			s.mergeRunning = false
			if err == nil {
				s.mergeRevision = ""
				s.mergeVisible = false
				s.err = ""
			}
		})
		if err != nil {
			s.setError(err)
		}
	})
}
