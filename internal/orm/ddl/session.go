package ddl

import (
	"context"
	"os"
	"os/signal"
	"sync"
)

type Session struct {
	dropErr   error
	drop      func(context.Context) error
	signals   chan os.Signal
	watchStop chan struct{}
	dropOnce  sync.Once
	stopOnce  sync.Once
}

func newSession(drop func(context.Context) error) *Session {
	return &Session{drop: drop}
}

func (s *Session) Close(ctx context.Context) error {
	if s == nil {
		return nil
	}
	s.stopWatcher()
	return s.dropTables(ctx)
}

func (s *Session) dropTables(ctx context.Context) error {
	s.dropOnce.Do(func() {
		if s.drop != nil {
			s.dropErr = s.drop(ctx)
		}
	})
	return s.dropErr
}

func (s *Session) stopWatcher() {
	if s.watchStop == nil {
		return
	}
	s.stopOnce.Do(func() {
		signal.Stop(s.signals)
		close(s.watchStop)
	})
}
