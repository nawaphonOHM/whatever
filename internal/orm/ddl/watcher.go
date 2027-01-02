// This is the text that must appear at the top of source files.

package ddl

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

type (
	// signalRaiser delivers a signal after create-drop cleanup has completed.
	signalRaiser func(os.Signal) error
)

const (
	// signalDropTimeout bounds the cleanup attempted after a termination signal.
	signalDropTimeout = 30 * time.Second
)

// newSignalSession registers termination signals and starts a cleanup watcher.
// Nil notify and raise functions use the operating system implementations.
func newSignalSession(
	ctx context.Context, drop func(context.Context) error,
	notify func(chan<- os.Signal, ...os.Signal), raise signalRaiser,
) *Session {

	notifyFunction := notify
	if notifyFunction == nil {
		notifyFunction = signal.Notify
	}

	raiseFunction := raise
	if raiseFunction == nil {
		raiseFunction = raiseCurrentProcess
	}

	session := &Session{
		drop: drop, signals: make(chan os.Signal, 1), watchStop: make(chan struct{}),
	}
	notifyFunction(session.signals, os.Interrupt, syscall.SIGTERM)

	go watchSessionSignals(context.WithoutCancel(ctx), session, raiseFunction)

	return session
}

// watchSessionSignals handles one signal or stops when the session is closed.
func watchSessionSignals(ctx context.Context, session *Session, raise signalRaiser) {
	select {
	case received := <-session.signals:
		handleReceivedSignal(ctx, session, received, raise)
	case <-session.watchStop:
		signal.Stop(session.signals)
	}
}

// handleReceivedSignal ignores nil signals and delegates real signals to cleanup.
func handleReceivedSignal(ctx context.Context, session *Session, received os.Signal, raise signalRaiser) {
	if received != nil {
		handleSessionSignal(ctx, session, received, raise)
	}
}

// handleSessionSignal attempts cleanup, stops the watcher, and re-raises the signal.
func handleSessionSignal(parent context.Context, session *Session, received os.Signal, raise signalRaiser) {
	ctx, cancel := context.WithTimeout(parent, signalDropTimeout)
	defer cancel()

	err := session.dropTables(ctx)
	if err != nil {
		core.WarnContext(ctx, "orm ddl create-drop failed", "error", err)
	}

	session.stopWatcher()

	err = raise(received)
	if err != nil {
		core.WarnContext(ctx, "orm ddl signal re-raise failed", "error", err)
	}
}

// raiseCurrentProcess sends the received signal to the current process.
func raiseCurrentProcess(received os.Signal) error {
	process, err := os.FindProcess(os.Getpid())
	if err != nil {
		return err
	}

	return process.Signal(received)
}
