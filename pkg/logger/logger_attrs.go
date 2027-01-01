/*
This is the text that must appear at the top of source files.
*/

package logger

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

const (
	// errorsAttrKey identifies errors recorded by the request handler.
	errorsAttrKey = "errors"
	// requestIDAttrKey identifies the request correlation ID.
	requestIDAttrKey = "request_id"
	// methodAttrKey identifies the HTTP request method.
	methodAttrKey = "method"
	// pathAttrKey identifies the URL path.
	pathAttrKey = "path"
	// queryAttrKey identifies the raw URL query.
	queryAttrKey = "query"
	// statusAttrKey identifies the response status.
	statusAttrKey = "status"
	// latencyMSAttrKey identifies latency in milliseconds.
	latencyMSAttrKey = "latency_ms"
	// latencyAttrKey identifies the request duration.
	latencyAttrKey = "latency"
	// clientIPAttrKey identifies the client IP address.
	clientIPAttrKey = "client_ip"
	// userAgentAttrKey identifies the request user agent.
	userAgentAttrKey = "user_agent"
	// bytesOutAttrKey identifies the response size.
	bytesOutAttrKey = "bytes_out"
	// requestURLAttrKey identifies the request URI.
	requestURLAttrKey = "request_url"
	// protocolAttrKey identifies the HTTP protocol.
	protocolAttrKey = "protocol"
)

// appendContextAttrs adds trace identifiers and request errors to the base attributes.
func appendContextAttrs(ginCtx *gin.Context, base []slog.Attr) []slog.Attr {
	res := append([]slog.Attr(nil), base...)

	res = append(res, traceAttrs(ginCtx)...)
	if len(ginCtx.Errors) > 0 {
		res = append(res, slog.String(errorsAttrKey, ginCtx.Errors.String()))
	}

	return res
}

// buildStandardBaseAttrs constructs attributes for the standard logging format.
func buildStandardBaseAttrs(ginCtx *gin.Context, latency time.Duration) []slog.Attr {
	return []slog.Attr{
		slog.String(requestIDAttrKey, GetRequestID(ginCtx)),
		slog.String(methodAttrKey, ginCtx.Request.Method),
		slog.String(pathAttrKey, ginCtx.Request.URL.Path),
		slog.String(queryAttrKey, ginCtx.Request.URL.RawQuery),
		slog.Int(statusAttrKey, ginCtx.Writer.Status()),
		slog.Int64(latencyMSAttrKey, latency.Milliseconds()),
		slog.Duration(latencyAttrKey, latency),
		slog.String(clientIPAttrKey, ginCtx.ClientIP()),
		slog.String(userAgentAttrKey, ginCtx.Request.UserAgent()),
		slog.Int(bytesOutAttrKey, ginCtx.Writer.Size()),
	}
}

// requestURL returns the request URI when a URL is available.
func requestURL(req *http.Request) string {
	if req == nil || req.URL == nil {
		return ""
	}

	return req.URL.RequestURI()
}

// buildGCPBaseAttrs constructs attributes consumed by the GCP handler.
func buildGCPBaseAttrs(ginCtx *gin.Context, latency time.Duration) []slog.Attr {
	attrs := []slog.Attr{
		slog.String(requestIDAttrKey, GetRequestID(ginCtx)),
		slog.String(methodAttrKey, ginCtx.Request.Method),
		slog.String(requestURLAttrKey, requestURL(ginCtx.Request)),
		slog.Int(statusAttrKey, ginCtx.Writer.Status()),
		slog.Duration(latencyAttrKey, latency),
		slog.String(clientIPAttrKey, ginCtx.ClientIP()),
		slog.String(userAgentAttrKey, ginCtx.Request.UserAgent()),
	}
	if ginCtx.Writer.Size() >= 0 {
		attrs = append(attrs, slog.Int(bytesOutAttrKey, ginCtx.Writer.Size()))
	}

	if ginCtx.Request.Proto != "" {
		attrs = append(attrs, slog.String(protocolAttrKey, ginCtx.Request.Proto))
	}

	return attrs
}

// selectBaseAttrs chooses the attribute layout for the given handler.
func selectBaseAttrs(ginCtx *gin.Context, latency time.Duration, h slog.Handler) []slog.Attr {
	if core.IsGCPHandler(h) {
		return buildGCPBaseAttrs(ginCtx, latency)
	}

	return buildStandardBaseAttrs(ginCtx, latency)
}

// buildLogAttrsForHandler creates request attributes when a request is present.
func buildLogAttrsForHandler(ginCtx *gin.Context, latency time.Duration, h slog.Handler) []slog.Attr {
	if ginCtx == nil || ginCtx.Request == nil {
		return nil
	}

	return appendContextAttrs(ginCtx, selectBaseAttrs(ginCtx, latency, h))
}
