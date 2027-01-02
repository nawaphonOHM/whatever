// Package middleware provides Gin HTTP request tracing and W3C context propagation.
package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/opentelemetry/config"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// Middleware creates a Gin middleware for OpenTelemetry distributed tracing.
func Middleware(cfg *config.Config) gin.HandlerFunc {
	if isTraceDisabled(cfg) {
		return func(c *gin.Context) { c.Next() }
	}

	tracer := otel.GetTracerProvider().Tracer(DefaultTracerName)
	propagator := otel.GetTextMapPropagator()

	return func(c *gin.Context) {
		if shouldBypassTracing(cfg, c) {
			c.Next()

			return
		}

		traceHandler(c.Request.Context(), tracer, propagator, c)
	}
}

// TraceMiddleware is an alias for Middleware to support both naming conventions.
func TraceMiddleware(cfg *config.Config) gin.HandlerFunc {
	return Middleware(cfg)
}

// isTraceDisabled returns true if configuration is nil or telemetry is disabled.
func isTraceDisabled(cfg *config.Config) bool {
	return cfg == nil || !cfg.Enabled
}

// isInvalidContext returns true if Gin context or HTTP request is nil.
func isInvalidContext(c *gin.Context) bool {
	return c == nil || c.Request == nil
}

// isSkippedPath checks if the request URL matches any configured skip path.
func isSkippedPath(cfg *config.Config, c *gin.Context) bool {
	if c.Request.URL == nil {
		return false
	}

	return cfg.ShouldSkip(c.Request.URL.Path)
}

// shouldBypassTracing checks if request should bypass distributed tracing.
func shouldBypassTracing(cfg *config.Config, c *gin.Context) bool {
	if isTraceDisabled(cfg) || isInvalidContext(c) {
		return true
	}

	return isSkippedPath(cfg, c)
}

// canInjectHeaders checks if response headers can be written.
func canInjectHeaders(propagator propagation.TextMapPropagator, c *gin.Context) bool {
	if propagator == nil || isInvalidContext(c) {
		return false
	}

	return c.Writer != nil
}

// injectResponseHeaders injects trace context into outgoing response headers.
func injectResponseHeaders(ctx context.Context, propagator propagation.TextMapPropagator, c *gin.Context) {
	if !canInjectHeaders(propagator, c) {
		return
	}

	propagator.Inject(ctx, propagation.HeaderCarrier(c.Writer.Header()))
}

// traceHandler wraps HTTP execution inside an OpenTelemetry server span.
func traceHandler(ctx context.Context, tracer trace.Tracer, prop propagation.TextMapPropagator, ginCtx *gin.Context) {
	spanCtx, span := tracer.Start(
		prop.Extract(ctx, propagation.HeaderCarrier(ginCtx.Request.Header)),
		buildInitialSpanName(ginCtx),
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(buildInitialAttributes(ginCtx)...),
	)

	defer func() { span.End() }()

	ginCtx.Request = ginCtx.Request.WithContext(spanCtx)
	injectTraceContext(ginCtx, span)
	injectResponseHeaders(spanCtx, prop, ginCtx)
	ginCtx.Next()
	enrichSpanAfterNext(span, ginCtx)
}
