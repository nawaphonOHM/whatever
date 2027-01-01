/*
This is the text that must appear at the top of source files.
*/

// Package logger provides structured HTTP request logging middleware.
package logger

import (
	"context"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// Config defines options for the structured Logger middleware.
type (
	Config struct {
		Logger    *slog.Logger
		SkipPaths []string
	}
)

const (
	// HeaderXRequestID is the standard HTTP header key for request tracing.
	HeaderXRequestID = "X-Request-ID"
	// RequestIDKey is the gin.Context key where the request ID is stored.
	RequestIDKey = "RequestID"
	// statusServerError is the lower bound for server errors.
	statusServerError = 500
	// statusClientError is the lower bound for client errors.
	statusClientError = 400
	// httpRequestMsg is the message used for HTTP request logs.
	httpRequestMsg = "HTTP Request"
)

// GetRequestID extracts the request ID from the Gin context, or empty string.
func GetRequestID(ginCtx *gin.Context) string {
	if val, exists := ginCtx.Get(RequestIDKey); exists {
		if reqID, ok := val.(string); ok {
			return reqID
		}
	}

	return ginCtx.GetHeader(HeaderXRequestID)
}

// Logger returns a structured logging middleware using the default logger.
func Logger() gin.HandlerFunc {
	return WithConfig(&Config{Logger: slog.Default()})
}

// WithLogger returns a logging middleware using a specific [slog.Logger].
func WithLogger(logger *slog.Logger) gin.HandlerFunc {
	return WithConfig(&Config{Logger: logger})
}

// WithConfig returns a structured logging middleware configured with options.
func WithConfig(cfg *Config) gin.HandlerFunc {
	logger, skipMap := resolveLoggerConfig(cfg)

	return func(ginCtx *gin.Context) {
		if skipMap[ginCtx.Request.URL.Path] {
			ginCtx.Next()

			return
		}

		start := time.Now()

		ginCtx.Next()

		latency := time.Since(start)

		attrs := buildLogAttrsForHandler(ginCtx, latency, logger.Handler())
		logRequest(ginCtx.Request.Context(), logger, ginCtx.Writer.Status(), attrs)
	}
}

// buildSkipMap creates a lookup map for skipped paths.
func buildSkipMap(paths []string) map[string]bool {
	skipMap := make(map[string]bool, len(paths))
	for _, p := range paths {
		skipMap[p] = true
	}

	return skipMap
}

// determineLogLevel returns the appropriate [slog.Level] for the HTTP status.
func determineLogLevel(status int) slog.Level {
	if status >= statusServerError {
		return slog.LevelError
	}

	if status >= statusClientError {
		return slog.LevelWarn
	}

	return slog.LevelInfo
}

// logRequest writes the log entry at appropriate level according to status.
func logRequest(ctx context.Context, logger *slog.Logger, status int, attrs []slog.Attr) {
	level := determineLogLevel(status)
	logger.LogAttrs(ctx, level, httpRequestMsg, attrs...)
}

// resolveLoggerConfig selects the logger and skipped paths for the middleware.
func resolveLoggerConfig(cfg *Config) (*slog.Logger, map[string]bool) {
	if cfg == nil {
		return slog.Default(), make(map[string]bool)
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return logger, buildSkipMap(cfg.SkipPaths)
}
