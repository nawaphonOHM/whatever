// This is the text that must appear at the top of source files.

package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/problem"
)

const (
	// logRequestIDKey identifies the recovered request in logs.
	logRequestIDKey = "request_id"
	// logPathKey records the request path.
	logPathKey = "path"
	// logMethodKey records the request method.
	logMethodKey = "method"
	// logErrorKey records the recovered panic value.
	logErrorKey = "error"
	// logStackTraceKey records the stack at recovery.
	logStackTraceKey = "stack_trace"
)

// Recovery returns a middleware that recovers from any panics,
// logs the error and stack trace, and returns a structured 500 JSON response.
func Recovery() gin.HandlerFunc {
	return RecoveryWithLogger(nil)
}

// RecoveryWithLogger returns a panic recovery middleware using custom logger.
func RecoveryWithLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			r := recover()
			if r != nil {
				l := resolveRecoveryLogger(logger)
				logAndAbortPanic(ctx, l, r)
			}
		}()

		ctx.Next()
	}
}

// logAndAbortPanic logs panic details and writes an error response.
func logAndAbortPanic(ctx *gin.Context, logger *slog.Logger, panicValue any) {
	reqID := GetRequestID(ctx)
	stack := string(debug.Stack())

	logger.ErrorContext(
		ctx.Request.Context(),
		"panic recovered during request processing",
		slog.String(logRequestIDKey, reqID),
		slog.String(logPathKey, ctx.Request.URL.Path),
		slog.String(logMethodKey, ctx.Request.Method),
		slog.String(logErrorKey, fmt.Sprint(panicValue)),
		slog.String(logStackTraceKey, stack),
	)

	ctx.Abort()

	resp := problem.New(
		http.StatusInternalServerError,
		"INTERNAL_SERVER_ERROR",
		"An unexpected internal server error occurred",
	)
	resp.Write(ctx)
}

// resolveRecoveryLogger uses the active default when no logger was supplied.
func resolveRecoveryLogger(logger *slog.Logger) *slog.Logger {
	if logger != nil {
		return logger
	}

	return core.Default().Slog()
}
