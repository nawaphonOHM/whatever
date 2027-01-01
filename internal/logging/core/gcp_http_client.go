/* This is the text that must appear at the top of source files. */

package core

import (
	"log/slog"
)

// isUserAgentKey recognizes the supported user-agent aliases.
func isUserAgentKey(k string) bool {
	return k == "user_agent" || k == "userAgent"
}

// isRemoteIPKey recognizes the supported client and remote IP aliases.
func isRemoteIPKey(k string) bool {
	switch k {
	case "client_ip", "remoteIp", "remote_ip", "clientIp":
		return true
	}

	return false
}

// resolveAttrString resolves LogValuers and accepts only string values.
func resolveAttrString(a slog.Attr) (string, bool) {
	resolved := a.Value.Resolve()
	if resolved.Kind() != slog.KindString {
		return "", false
	}

	return resolved.String(), true
}

// setStrField stores the attr string value into dst when dst is unset and consumes empty strings.
func setStrField(dst *string, a slog.Attr) bool {
	val, ok := resolveAttrString(a)
	if !ok {
		return false
	}

	if *dst == "" {
		*dst = val
		return true
	}

	return val == ""
}

// applyUserAgent consumes a supported user-agent string according to setStrField.
func applyUserAgent(req *HttpRequest, a slog.Attr) bool {
	if !isUserAgentKey(a.Key) {
		return false
	}

	return setStrField(&req.UserAgent, a)
}

// applyRemoteIP consumes a supported client IP string according to setStrField.
func applyRemoteIP(req *HttpRequest, a slog.Attr) bool {
	if !isRemoteIPKey(a.Key) {
		return false
	}

	return setStrField(&req.RemoteIP, a)
}

// applyUserAgentOrIP tries the user-agent and client IP attributes in that order.
func applyUserAgentOrIP(req *HttpRequest, a slog.Attr) bool {
	if applyUserAgent(req, a) {
		return true
	}

	return applyRemoteIP(req, a)
}

// applyProtocol consumes a protocol string according to setStrField.
func applyProtocol(req *HttpRequest, a slog.Attr) bool {
	if a.Key != "protocol" {
		return false
	}

	return setStrField(&req.Protocol, a)
}

// applySizeOrProtocol tries the response-size and protocol attributes in that order.
func applySizeOrProtocol(req *HttpRequest, a slog.Attr) bool {
	if applyResponseSize(req, a) {
		return true
	}

	return applyProtocol(req, a)
}

// applyClientHTTPAttr tries client identity, response-size, and protocol attributes.
func applyClientHTTPAttr(req *HttpRequest, a slog.Attr) bool {
	if applyUserAgentOrIP(req, a) {
		return true
	}

	return applySizeOrProtocol(req, a)
}
