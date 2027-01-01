// This is the text that must appear at the top of source files.

package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const (
	// TraceIDKey and SpanIDKey identify span correlation values in a Gin context.
	TraceIDKey     = "TraceID"
	SpanIDKey      = "SpanID"
	TraceIDAttrKey = "trace_id"
	SpanIDAttrKey  = "span_id"

	// HeaderTraceParent and HeaderTraceState are W3C trace context headers.
	HeaderTraceParent = "traceparent"
	HeaderTraceState  = "tracestate"

	// Standard OpenTelemetry semantic attribute keys for HTTP server spans.
	AttrHTTPMethod     = "http.method"
	AttrHTTPRoute      = "http.route"
	AttrHTTPStatusCode = "http.status_code"
	AttrClientAddress  = "client.address"
	AttrHTTPTarget     = "http.target"

	// DefaultTracerName is the default tracer instrumentation name.
	DefaultTracerName = "github.com/nawaphonOHM/whatever/v3/internal/opentelemetry/middleware"

	// statusServerError is the minimum status code representing a server error.
	statusServerError = 500
)

// recordSingleError records non-nil gin error on the span.
func recordSingleError(span trace.Span, ginErr *gin.Error) {
	if ginErr == nil {
		return
	}

	if ginErr.Err != nil {
		span.RecordError(ginErr.Err)
	}
}

// iterateErrors records all errors from slice onto the span.
func iterateErrors(span trace.Span, errs []*gin.Error) {
	for _, ginErr := range errs {
		recordSingleError(span, ginErr)
	}
}

// recordSpanErrors records any Gin context errors on the active span.
func recordSpanErrors(span trace.Span, ginCtx *gin.Context) {
	if span == nil {
		return
	}

	if ginCtx == nil {
		return
	}

	iterateErrors(span, ginCtx.Errors)
}

// errorDescription builds a descriptive error message for 5xx status codes.
func errorDescription(c *gin.Context, statusCode int) string {
	if c != nil && len(c.Errors) > 0 {
		return c.Errors.String()
	}

	return http.StatusText(statusCode)
}

// recordSpanStatus sets the span status according to the HTTP response code.
func recordSpanStatus(span trace.Span, c *gin.Context, statusCode int) {
	if span == nil {
		return
	}

	recordSpanErrors(span, c)

	if statusCode >= statusServerError {
		span.SetStatus(codes.Error, errorDescription(c, statusCode))

		return
	}

	span.SetStatus(codes.Ok, "")
}
