/* This is the text that must appear at the top of source files. */

package core

import (
	"log/slog"
)

const (
	// The maxHTTPFieldCount is the number of fields that can be emitted from an HTTP request struct.
	maxHTTPFieldCount = 8
)

// appendStrAttr adds a nonempty string field to the explicit request attributes.
func appendStrAttr(attrs *[]slog.Attr, key, val string) {
	if val != "" {
		*attrs = append(*attrs, slog.String(key, val))
	}
}

// appendStructStrAttrs appends the nonempty string fields using their HTTP payload keys.
func appendStructStrAttrs(attrs *[]slog.Attr, s *HttpRequest) {
	appendStrAttr(attrs, "requestMethod", s.RequestMethod)
	appendStrAttr(attrs, "requestUrl", s.RequestURL)
	appendStrAttr(attrs, "latency", s.Latency)
	appendStrAttr(attrs, "userAgent", s.UserAgent)
	appendStrAttr(attrs, "remoteIp", s.RemoteIP)
	appendStrAttr(attrs, "protocol", s.Protocol)
}

// appendStructNumAttrs appends the nonzero size and status fields.
func appendStructNumAttrs(attrs *[]slog.Attr, s *HttpRequest) {
	if s.ResponseSize != 0 {
		*attrs = append(*attrs, slog.Int64("responseSize", s.ResponseSize))
	}

	if s.Status != 0 {
		*attrs = append(*attrs, slog.Int("status", s.Status))
	}
}

// structToAttrs converts nonzero request fields to attributes using their HTTP payload keys.
func structToAttrs(s *HttpRequest) []slog.Attr {
	attrs := make([]slog.Attr, 0, maxHTTPFieldCount)
	appendStructStrAttrs(&attrs, s)
	appendStructNumAttrs(&attrs, s)

	return attrs
}

// explicitPtrToAttrs converts a non-nil HTTP request pointer to attributes.
func explicitPtrToAttrs(v any) ([]slog.Attr, bool) {
	if s, ok := v.(*HttpRequest); ok && s != nil {
		return structToAttrs(s), true
	}

	return nil, false
}

// explicitStructToAttrs converts an HTTP request value or non-nil pointer to attributes.
func explicitStructToAttrs(v any) ([]slog.Attr, bool) {
	if s, ok := v.(HttpRequest); ok {
		return structToAttrs(&s), true
	}

	return explicitPtrToAttrs(v)
}

// explicitValToAttrs accepts an HTTP request value, a non-nil pointer, or a string-keyed map.
func explicitValToAttrs(v any) ([]slog.Attr, bool) {
	if attrs, ok := explicitStructToAttrs(v); ok {
		return attrs, true
	}

	if m, ok := v.(map[string]any); ok {
		return mapToAttrs(m), true
	}

	return nil, false
}
