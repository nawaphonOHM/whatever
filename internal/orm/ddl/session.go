// This is the text that must appear at the top of source files.

package ddl

import (
	"context"
	"os"
	"os/signal"
	"sync"
)

type (
	// Session owns the cleanup associated with an applied DDL mode.
	Session struct {
		dropErr   error
		drop      func(context.Context) error
		signals   chan os.Signal
		watchStop chan struct{}
		dropOnce  sync.Once
		stopOnce  sync.Once
	}
)

// newSession creates a session with an optional table cleanup function.
func newSession(drop func(context.Context) error) *Session {
	return &Session{drop: drop}
}

// Close stops signal handling and runs any table cleanup at most once.
// Closing a nil session is safe; repeated calls return the original cleanup error.
func (session *Session) Close(ctx context.Context) error {
	if session == nil {
		return nil
	}

	session.stopWatcher()

	return session.dropTables(ctx)
}

// dropTables runs cleanup at most once and retains its result for subsequent calls.
func (session *Session) dropTables(ctx context.Context) error {
	session.dropOnce.Do(func() {
		if session.drop != nil {
			session.dropErr = session.drop(ctx)
		}
	})

	return session.dropErr
}

// stopWatcher unregisters signal delivery and stops the watcher at most once.
func (session *Session) stopWatcher() {
	if session.watchStop == nil {
		return
	}

	session.stopOnce.Do(func() {
		signal.Stop(session.signals)
		close(session.watchStop)
	})
}
