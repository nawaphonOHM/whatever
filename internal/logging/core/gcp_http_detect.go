/* This is the text that must appear at the top of source files. */

package core

import (
	"log/slog"
	"strings"
)

// isHTTPMessage recognizes the case-insensitive message forms that enable flat HTTP extraction.
func isHTTPMessage(msg string) bool {
	return strings.EqualFold(msg, "HTTP Request") ||
		strings.EqualFold(msg, "http_request") ||
		strings.EqualFold(msg, "gin")
}

// isExplicitHTTPKey recognizes the keys used for an explicit HTTP payload.
func isExplicitHTTPKey(k string) bool {
	return k == "httpRequest" || k == "http_request"
}

// hasExplicitHTTPAttr checks for an explicit HTTP key without inspecting its value.
func hasExplicitHTTPAttr(attrs []slog.Attr) bool {
	for i := range attrs {
		if isExplicitHTTPKey(attrs[i].Key) {
			return true
		}
	}

	return false
}
