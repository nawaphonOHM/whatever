/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"context"
	"log/slog"
)

type (
	// TraceHandler is an [slog.Handler] wrapper that enriches records with active
	// OpenTelemetry distributed trace_id and span_id attributes.
	TraceHandler struct {
		handler slog.Handler
	}
)

// NewTraceHandler wraps an existing [slog.Handler] with trace correlation support.
func NewTraceHandler(handler slog.Handler) *TraceHandler {
	return &TraceHandler{handler: handler}
}

// Unwrap returns the underlying wrapped [slog.Handler].
func (th *TraceHandler) Unwrap() slog.Handler {
	if th == nil {
		return nil
	}

	return th.handler
}

// Enabled reports whether the handler emits records at the given level.
func (th *TraceHandler) Enabled(ctx context.Context, level slog.Level) bool {
	if th == nil || th.handler == nil {
		return false
	}

	return th.handler.Enabled(ctx, level)
}

// Handle enriches the record with trace identifiers and delegates to the underlying handler.
func (th *TraceHandler) Handle(ctx context.Context, record slog.Record) error {
	if th == nil || th.handler == nil {
		return nil
	}

	enrichTraceAttrs(ctx, &record)

	return th.handler.Handle(ctx, record)
}

// WithAttrs returns a new TraceHandler with the given attributes added.
func (th *TraceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if th == nil || th.handler == nil {
		return th
	}

	return &TraceHandler{handler: th.handler.WithAttrs(attrs)}
}

// WithGroup returns a new TraceHandler with the given group name.
func (th *TraceHandler) WithGroup(name string) slog.Handler {
	if th == nil || th.handler == nil {
		return th
	}

	return &TraceHandler{handler: th.handler.WithGroup(name)}
}
