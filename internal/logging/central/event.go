/* This is the text that must appear at the top of source files. */

// Package central provides the asynchronous central logging worker.
package central

import (
	"context"
	"log/slog"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
)

type (
	// ExitFlag determines post-logging termination behavior.
	ExitFlag int

	// LogEvent represents an envelope dispatched to the Central Log worker.
	LogEvent struct {
		Timestamp time.Time
		Ctx       context.Context
		Logger    *slog.Logger
		Stack     *callstack.CallStack
		Err       error
		flushCh   chan struct{}
		Message   string
		Attrs     []slog.Attr
		Level     slog.Level
		ExitFlag  ExitFlag
	}
)

const (
	// ExitNone logs the event without invoking the exit function.
	ExitNone ExitFlag = iota
	// ExitGraceful invokes the exit function with status 0 after draining the queue.
	ExitGraceful
	// ExitAbnormal logs a stack and invokes the exit function with status 1 after draining the queue.
	ExitAbnormal
)

const (
	// logKeyCallstack is the key for the call stack snapshot.
	logKeyCallstack = "callstack"
	// logKeyError is the key for event errors.
	logKeyError = "error"
	// logKeyExitFlag is the key for exit flags.
	logKeyExitFlag = "exit_flag"
)

// String returns the flag name, or ExitUnknown for an unrecognized value.
func (f ExitFlag) String() string {
	names := [...]string{"ExitNone", "ExitGraceful", "ExitAbnormal"}
	if f >= 0 && f < ExitFlag(len(names)) {
		return names[f]
	}

	return "ExitUnknown"
}

// NewLogEvent creates a basic LogEvent.
func NewLogEvent(ctx context.Context, level slog.Level, msg string, attrs ...slog.Attr) *LogEvent {
	return &LogEvent{
		Ctx:       ctx,
		Message:   msg,
		Level:     level,
		Attrs:     attrs,
		Timestamp: time.Now(),
	}
}

// hasStackFrames reports whether a stack contains any frames.
func hasStackFrames(stack *callstack.CallStack) bool {
	return stack != nil && stack.Len() > 0
}

// logAbnormalStack logs the event's stack when it is available.
func logAbnormalStack(ctx context.Context, event *LogEvent, logger *slog.Logger) {
	if logger == nil {
		return
	}

	stack := resolveEventStack(event)
	if hasStackFrames(stack) {
		stackText := stack.String()
		logger.LogAttrs(ctx, slog.LevelError, "Call stack snapshot",
			slog.String(logKeyCallstack, stackText))
	}
}

// resolveEventStack selects the event's explicit or context-derived stack.
func resolveEventStack(event *LogEvent) *callstack.CallStack {
	if event == nil {
		return callstack.DefaultStack()
	}

	if event.Stack != nil {
		return event.Stack
	}

	return resolveContextStack(event.Ctx)
}

// resolveContextStack falls back to the default stack when needed.
func resolveContextStack(ctx context.Context) *callstack.CallStack {
	if ctx == nil {
		return callstack.DefaultStack()
	}

	if stack := callstack.FromContext(ctx); stack != nil {
		return stack
	}

	return callstack.DefaultStack()
}
