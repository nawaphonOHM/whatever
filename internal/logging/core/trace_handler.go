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
func (traceHandler *TraceHandler) Unwrap() slog.Handler {
	if traceHandler == nil {
		return nil
	}

	return traceHandler.handler
}

// Enabled reports whether the handler emits records at the given level.
func (traceHandler *TraceHandler) Enabled(ctx context.Context, level slog.Level) bool {
	if traceHandler == nil || traceHandler.handler == nil {
		return false
	}

	return traceHandler.handler.Enabled(ctx, level)
}

// Handle enriches the record with trace identifiers and delegates to the underlying handler.
func (traceHandler *TraceHandler) Handle(ctx context.Context, record slog.Record) error {
	if traceHandler == nil || traceHandler.handler == nil {
		return nil
	}

	enrichTraceAttrs(ctx, &record)

	return traceHandler.handler.Handle(ctx, record)
}

// WithAttrs returns a new TraceHandler with the given attributes added.
func (traceHandler *TraceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if traceHandler == nil || traceHandler.handler == nil {
		return traceHandler
	}

	return &TraceHandler{handler: traceHandler.handler.WithAttrs(attrs)}
}

// WithGroup returns a new TraceHandler with the given group name.
func (traceHandler *TraceHandler) WithGroup(name string) slog.Handler {
	if traceHandler == nil || traceHandler.handler == nil {
		return traceHandler
	}

	return &TraceHandler{handler: traceHandler.handler.WithGroup(name)}
}
