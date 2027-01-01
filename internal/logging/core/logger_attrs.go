/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"context"
	"log/slog"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
)

// With returns a new Logger that includes the given attributes.
func (lg *Logger) With(args ...any) *Logger {
	if lg.isNil() {
		return nil
	}

	subSlog := lg.Logger.With(args...)

	return &Logger{
		Logger:   subSlog,
		handler:  lg.handler,
		exitFunc: lg.exitFunc,
		closer:   lg.closer,
		worker:   lg.worker,
	}
}

// WithGroup returns a new Logger that starts a group.
func (lg *Logger) WithGroup(name string) *Logger {
	if lg.isNil() {
		return nil
	}

	subSlog := lg.Logger.WithGroup(name)

	return &Logger{
		Logger:   subSlog,
		handler:  lg.handler,
		exitFunc: lg.exitFunc,
		closer:   lg.closer,
		worker:   lg.worker,
	}
}

// executeExit invokes the configured exit function with status 1, falling back to the process exit function.
func (lg *Logger) executeExit() {
	if lg.exitFunc != nil {
		lg.exitFunc(1)

		return
	}

	osExit := osExitFallback()
	osExit(1)
}

// osExitFallback returns the default process exit function for a logger without an override.
func osExitFallback() func(int) {
	return resolveExitFunc(nil)
}

// Log logs at the given [slog.Level] through the central worker.
func (lg *Logger) Log(ctx context.Context, level slog.Level, msg string, args ...any) {
	if lg.isNil() {
		return
	}

	normCtx := normalizeContext(ctx)
	attrs := argsToAttrs(args)
	if lg.worker != nil {
		lg.worker.Enqueue(&central.LogEvent{
			Ctx:       normCtx,
			Logger:    lg.Logger,
			Message:   msg,
			Level:     level,
			Attrs:     attrs,
			Timestamp: time.Now(),
		})

		return
	}

	lg.Logger.Log(normCtx, level, msg, args...)
}

// LogAttrs logs at the given [slog.Level] with [slog.Attr] values through the central worker.
func (lg *Logger) LogAttrs(ctx context.Context, level slog.Level, msg string, attrs ...slog.Attr) {
	if lg.isNil() {
		return
	}

	normCtx := normalizeContext(ctx)
	if lg.worker != nil {
		lg.worker.Enqueue(&central.LogEvent{
			Ctx:       normCtx,
			Logger:    lg.Logger,
			Message:   msg,
			Level:     level,
			Attrs:     attrs,
			Timestamp: time.Now(),
		})

		return
	}

	lg.Logger.LogAttrs(normCtx, level, msg, attrs...)
}
