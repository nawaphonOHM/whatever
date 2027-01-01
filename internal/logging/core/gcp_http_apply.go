/* This is the text that must appear at the top of source files. */

package core

import (
	"log/slog"
)

// httpAttrContext holds temporary pointers for URL and latency parsing state.
type (
	httpAttrContext struct {
		pathVal       *string
		queryVal      *string
		latencyFromMs *bool
	}
)

// applyBasicHTTPAttr consumes method, path, query, or URL attributes.
func applyBasicHTTPAttr(req *HttpRequest, a slog.Attr, ctx *httpAttrContext) bool {
	if applyMethodOrPath(req, a, ctx.pathVal) {
		return true
	}

	return applyQueryOrURL(req, a, ctx.queryVal)
}

// applyExtendedHTTPAttr consumes status, latency, or client-related attributes.
func applyExtendedHTTPAttr(req *HttpRequest, a slog.Attr, latencyFromMs *bool) bool {
	if applyStatusOrLatency(req, a, latencyFromMs) {
		return true
	}

	return applyClientHTTPAttr(req, a)
}

// applyHTTPAttr consumes recognized HTTP attributes, trying URL fields before other fields.
// A false result leaves the attribute available for the custom payload.
func applyHTTPAttr(req *HttpRequest, a slog.Attr, ctx *httpAttrContext) bool {
	if applyBasicHTTPAttr(req, a, ctx) {
		return true
	}

	return applyExtendedHTTPAttr(req, a, ctx.latencyFromMs)
}
