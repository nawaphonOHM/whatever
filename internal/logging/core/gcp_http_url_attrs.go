/* This is the text that must appear at the top of source files. */

package core

import (
	"log/slog"
)

// isMethodKey recognizes the supported request-method aliases.
func isMethodKey(k string) bool {
	switch k {
	case "method", "requestMethod", "request_method", "http_method":
		return true
	}

	return false
}

// isPathOrURLKey recognizes aliases whose values populate the request URL directly.
func isPathOrURLKey(k string) bool {
	switch k {
	case "requestUrl", "request_url", "url", "uri":
		return true
	}

	return false
}

// applyMethod consumes a recognized method string according to setStrField.
func applyMethod(req *HttpRequest, a slog.Attr) bool {
	if !isMethodKey(a.Key) {
		return false
	}

	return setStrField(&req.RequestMethod, a)
}

// applyPath collects a path only while no complete request URL has been set.
func applyPath(req *HttpRequest, a slog.Attr, pathVal *string) bool {
	if a.Key != "path" || req.RequestURL != "" {
		return false
	}

	return setStrField(pathVal, a)
}

// applyMethodOrPath tries the method and deferred path attributes in that order.
func applyMethodOrPath(req *HttpRequest, a slog.Attr, pathVal *string) bool {
	if applyMethod(req, a) {
		return true
	}

	return applyPath(req, a, pathVal)
}

// applyQuery collects a query only while no complete request URL has been set.
func applyQuery(req *HttpRequest, a slog.Attr, queryVal *string) bool {
	if a.Key != "query" || req.RequestURL != "" {
		return false
	}

	return setStrField(queryVal, a)
}

// applyURL consumes a recognized URL string according to setStrField.
func applyURL(req *HttpRequest, a slog.Attr) bool {
	if !isPathOrURLKey(a.Key) {
		return false
	}

	return setStrField(&req.RequestURL, a)
}

// applyQueryOrURL tries a deferred query before a direct URL attribute.
func applyQueryOrURL(req *HttpRequest, a slog.Attr, queryVal *string) bool {
	if applyQuery(req, a, queryVal) {
		return true
	}

	return applyURL(req, a)
}
