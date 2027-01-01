/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"context"
	"log/slog"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
)

// Trace logs at TRACE level.
func (lg *Logger) Trace(msg string, args ...any) {
	lg.TraceContext(context.Background(), msg, args...)
}

// TraceContext logs at TRACE level with context.
func (lg *Logger) TraceContext(ctx context.Context, msg string, args ...any) {
	if lg.isNil() {
		return
	}

	lg.Log(normalizeContext(ctx), config.SlogLevelTrace, msg, args...)
}

// Debug logs at DEBUG level.
func (lg *Logger) Debug(msg string, args ...any) {
	lg.DebugContext(context.Background(), msg, args...)
}

// DebugContext logs at DEBUG level with context.
func (lg *Logger) DebugContext(ctx context.Context, msg string, args ...any) {
	if lg.isNil() {
		return
	}

	lg.Log(normalizeContext(ctx), slog.LevelDebug, msg, args...)
}

// Info logs at INFO level.
func (lg *Logger) Info(msg string, args ...any) {
	lg.InfoContext(context.Background(), msg, args...)
}

// InfoContext logs at INFO level with context.
func (lg *Logger) InfoContext(ctx context.Context, msg string, args ...any) {
	if lg.isNil() {
		return
	}

	lg.Log(normalizeContext(ctx), slog.LevelInfo, msg, args...)
}

// Warn logs at WARN level.
func (lg *Logger) Warn(msg string, args ...any) {
	lg.WarnContext(context.Background(), msg, args...)
}

// WarnContext logs at WARN level with context.
func (lg *Logger) WarnContext(ctx context.Context, msg string, args ...any) {
	if lg.isNil() {
		return
	}

	lg.Log(normalizeContext(ctx), slog.LevelWarn, msg, args...)
}

// Error logs at ERROR level.
func (lg *Logger) Error(msg string, args ...any) {
	lg.ErrorContext(context.Background(), msg, args...)
}

// ErrorContext logs at ERROR level with context.
func (lg *Logger) ErrorContext(ctx context.Context, msg string, args ...any) {
	if lg.isNil() {
		return
	}

	lg.Log(normalizeContext(ctx), slog.LevelError, msg, args...)
}

// Fatal logs at FATAL level and exits.
func (lg *Logger) Fatal(msg string, args ...any) {
	lg.FatalContext(context.Background(), msg, args...)
}

// FatalContext logs at FATAL level with context and exits.
func (lg *Logger) FatalContext(ctx context.Context, msg string, args ...any) {
	if lg.isNil() {
		return
	}

	normCtx := normalizeContext(ctx)
	attrs := argsToAttrs(args)
	if lg.worker != nil {
		lg.dispatchFatal(normCtx, msg, attrs)

		return
	}

	lg.Log(normCtx, config.SlogLevelFatal, msg, args...)
	lg.executeExit()
}

// dispatchFatal queues a fatal event with its call stack and waits for the worker to process it.
func (lg *Logger) dispatchFatal(ctx context.Context, msg string, attrs []slog.Attr) {
	lg.worker.Enqueue(&central.LogEvent{
		Ctx:       ctx,
		Logger:    lg.Logger,
		Message:   msg,
		Level:     config.SlogLevelFatal,
		ExitFlag:  central.ExitAbnormal,
		Stack:     callstack.FromContext(ctx),
		Attrs:     attrs,
		Timestamp: time.Now(),
	})
	lg.worker.Flush()
}
