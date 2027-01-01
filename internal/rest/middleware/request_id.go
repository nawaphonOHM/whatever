// This is the text that must appear at the top of source files.

package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	// HeaderXRequestID is the standard HTTP header key for request tracing.
	HeaderXRequestID = "X-Request-ID"
	// RequestIDKey is the gin.Context key where the request ID is stored.
	RequestIDKey = "RequestID"
	// canonicalRequestIDHeader is the canonical spelling used by net/http.
	canonicalRequestIDHeader = "X-Request-Id"
)

// RequestID returns a middleware that injects or propagates an
// X-Request-ID header.
func RequestID() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		reqID := ctx.GetHeader(canonicalRequestIDHeader)
		if reqID == "" {
			reqID = uuid.New().String()
		}

		ctx.Set(RequestIDKey, reqID)
		ctx.Writer.Header().Set(canonicalRequestIDHeader, reqID)

		ctx.Next()
	}
}

// GetRequestID extracts the request ID from the Gin context, or empty
// string if not found.
func GetRequestID(ctx *gin.Context) string {
	if val, exists := ctx.Get(RequestIDKey); exists {
		if reqID, ok := val.(string); ok {
			return reqID
		}
	}

	// Fallback to reading from header directly if middleware was not executed
	return ctx.GetHeader(canonicalRequestIDHeader)
}
