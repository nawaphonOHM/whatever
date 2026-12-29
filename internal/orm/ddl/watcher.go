package ddl

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

type signalRaiser func(os.Signal) error

const signalDropTimeout = 30 * time.Second

func newSignalSession(
	drop func(context.Context) error, notify func(chan<- os.Signal, ...os.Signal), raise signalRaiser,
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
	go watchSessionSignals(session, raiseFunction)
	return session
}

func watchSessionSignals(session *Session, raise signalRaiser) {
	select {
	case received := <-session.signals:
		handleReceivedSignal(session, received, raise)
	case <-session.watchStop:
		signal.Stop(session.signals)
	}
}

func handleReceivedSignal(session *Session, received os.Signal, raise signalRaiser) {
	if received != nil {
		handleSessionSignal(session, received, raise)
	}
}

func handleSessionSignal(session *Session, received os.Signal, raise signalRaiser) {
	ctx, cancel := context.WithTimeout(context.Background(), signalDropTimeout)
	defer cancel()
	if err := session.dropTables(ctx); err != nil {
		core.WarnContext(ctx, "orm ddl create-drop failed", "error", err)
	}
	session.stopWatcher()
	if err := raise(received); err != nil {
		core.WarnContext(ctx, "orm ddl signal re-raise failed", "error", err)
	}
}

func raiseCurrentProcess(received os.Signal) error {
	process, err := os.FindProcess(os.Getpid())
	if err != nil {
		return err
	}
	return process.Signal(received)
}
