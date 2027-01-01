/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"context"
	"io"
	"log/slog"
	"os"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
)

type (
	// Logger wraps [slog.Logger] with OpenTelemetry trace correlation,
	// TRACE and FATAL logging methods, central worker dispatch, injectable exit functions, and closer management.
	Logger struct {
		*slog.Logger
		handler  slog.Handler
		exitFunc func(int)
		closer   io.Closer
		worker   *central.Worker
	}
)

// Slog returns the underlying standard [slog.Logger].
func (lg *Logger) Slog() *slog.Logger {
	if lg == nil || lg.Logger == nil {
		return slog.Default()
	}

	return lg.Logger
}

// Handler returns the underlying [slog.Handler].
func (lg *Logger) Handler() slog.Handler {
	if lg == nil {
		return nil
	}

	return lg.handler
}

// Worker returns the underlying central.Worker.
func (lg *Logger) Worker() *central.Worker {
	if lg == nil {
		return nil
	}

	return lg.worker
}

// Flush blocks until all queued log events in the central worker are processed.
func (lg *Logger) Flush() {
	if lg != nil && lg.worker != nil {
		lg.worker.Flush()
	}
}

// ExitFunc returns the currently configured exit function.
func (lg *Logger) ExitFunc() func(int) {
	if lg == nil || lg.exitFunc == nil {
		return os.Exit
	}

	return lg.exitFunc
}

// SetExitFunc updates the function invoked upon Fatal/FatalContext.
func (lg *Logger) SetExitFunc(fn func(int)) {
	if lg == nil {
		return
	}

	lg.exitFunc = resolveExitFunc(fn)
	if lg.worker != nil {
		lg.worker.SetExitFunc(lg.exitFunc)
	}
}

// Close closes the underlying worker and closer if applicable.
func (lg *Logger) Close() error {
	if lg == nil {
		return nil
	}

	err := closeWorker(lg.worker)
	if err != nil {
		return err
	}

	return closeCloser(lg.closer)
}

// closeWorker closes a non-nil worker and propagates its close error.
func closeWorker(worker *central.Worker) error {
	if worker == nil {
		return nil
	}

	return worker.Close()
}

// closeCloser closes a non-nil output closer and propagates its close error.
func closeCloser(closer io.Closer) error {
	if closer == nil {
		return nil
	}

	return closer.Close()
}

// isNil reports whether the wrapper or its underlying slog logger is nil.
func (lg *Logger) isNil() bool {
	return lg == nil || lg.Logger == nil
}

// normalizeContext substitutes a background context for a nil context.
func normalizeContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}

	return ctx
}
