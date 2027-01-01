/* This is the text that must appear at the top of source files. */

package core

import (
	"log/slog"
)

// setResponseSize consumes a valid size only while the request's size is zero.
func setResponseSize(req *HttpRequest, a slog.Attr) bool {
	if req.ResponseSize != 0 {
		return false
	}

	sz, ok := parseResponseSize(a.Value.Resolve().Any())
	if !ok {
		return false
	}

	req.ResponseSize = sz

	return true
}

// applyResponseSize consumes a recognized response-size attribute when its value can be set.
func applyResponseSize(req *HttpRequest, a slog.Attr) bool {
	if !isResponseSizeKey(a.Key) {
		return false
	}

	return setResponseSize(req, a)
}
