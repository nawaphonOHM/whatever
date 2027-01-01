/*
This is the text that must appear at the top of source files.
*/

package logger

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/trace"
)

// Gin context IDs take precedence over IDs from the active OpenTelemetry span.
// Both the conventional Gin keys and the log attribute keys are accepted.
const (
	traceIDKey     = "TraceID"
	spanIDKey      = "SpanID"
	traceIDAttrKey = "trace_id"
	spanIDAttrKey  = "span_id"
)

// extractContextString gets string value from Gin key if present.
func extractContextString(ginCtx *gin.Context, key string) string {
	val, exists := ginCtx.Get(key)
	if !exists {
		return ""
	}

	str, ok := val.(string)
	if !ok {
		return ""
	}

	return str
}

// extractKey attempts to read a string value for a key from Gin context.
func extractKey(ginCtx *gin.Context, key string) string {
	if ginCtx == nil {
		return ""
	}

	return extractContextString(ginCtx, key)
}

// spanContext retrieves the span context from the Gin request context.
func spanContext(ginCtx *gin.Context) trace.SpanContext {
	if ginCtx == nil || ginCtx.Request == nil {
		return trace.SpanContext{}
	}

	return trace.SpanFromContext(ginCtx.Request.Context()).SpanContext()
}

// extractSpanTraceID retrieves trace ID from active request span context.
func extractSpanTraceID(ginCtx *gin.Context) string {
	sc := spanContext(ginCtx)
	if !sc.IsValid() {
		return ""
	}

	return sc.TraceID().String()
}

// extractSpanContextID retrieves span ID from active request span context.
func extractSpanContextID(ginCtx *gin.Context) string {
	sc := spanContext(ginCtx)
	if !sc.IsValid() {
		return ""
	}

	return sc.SpanID().String()
}

// extractTraceID gets the trace ID from the Gin context keys or active request span.
func extractTraceID(ginCtx *gin.Context) string {
	if id := extractKey(ginCtx, traceIDKey); id != "" {
		return id
	}

	if id := extractKey(ginCtx, traceIDAttrKey); id != "" {
		return id
	}

	return extractSpanTraceID(ginCtx)
}

// extractSpanID gets the span ID from the Gin context keys or active request span.
func extractSpanID(ginCtx *gin.Context) string {
	if id := extractKey(ginCtx, spanIDKey); id != "" {
		return id
	}

	if id := extractKey(ginCtx, spanIDAttrKey); id != "" {
		return id
	}

	return extractSpanContextID(ginCtx)
}

// traceAttrs returns log attributes for trace_id and span_id if available.
func traceAttrs(ginCtx *gin.Context) []slog.Attr {
	var list []slog.Attr

	if traceID := extractTraceID(ginCtx); traceID != "" {
		list = append(list, slog.String(traceIDAttrKey, traceID))
	}

	if spanID := extractSpanID(ginCtx); spanID != "" {
		list = append(list, slog.String(spanIDAttrKey, spanID))
	}

	return list
}
