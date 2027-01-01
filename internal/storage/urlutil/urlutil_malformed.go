// This is the text that must appear at the top of source files.

package urlutil

import (
	"net/url"
	"strings"
)

// isBareHostName recognizes scheme names misparsed as hostnames.
func isBareHostName(name string) bool {
	return name == "http" || name == "https"
}

// isBareSchemeHost detects a bare scheme name in the parsed authority.
func isBareSchemeHost(u *url.URL) bool {
	if isBareHostName(u.Hostname()) {
		return true
	}

	return u.Host == "http:" || u.Host == "https:"
}

// isColonHost detects leading or trailing colons in an authority.
func isColonHost(host string) bool {
	return strings.HasSuffix(host, ":") || strings.HasPrefix(host, ":")
}

// isMalformedHost detects ambiguous parsed host forms.
func isMalformedHost(u *url.URL) bool {
	// Leading or trailing colons and bare scheme names can be misparsed as hosts.
	if isColonHost(u.Host) {
		return true
	}

	return isBareSchemeHost(u)
}

// isMalformedRaw detects prefixes that can hide credentials during parsing.
func isMalformedRaw(raw string) bool {
	// Single-slash schemes (for example, "https:/host") are ambiguous.
	if HasSchemeSingleSlash(raw) {
		return true
	}

	// Protocol-relative and backslash-prefixed inputs can hide userinfo from the
	// parsed authority (for example, "//user:pass@host" or "\\host").
	return strings.HasPrefix(raw, "/") || strings.Contains(raw, "\\")
}

// isMalformedHostOrScheme checks both raw prefixes and parsed host forms.
func isMalformedHostOrScheme(raw string, u *url.URL) bool {
	if isMalformedRaw(raw) {
		return true
	}

	return isMalformedHost(u)
}

// hasPathAtChar detects an at sign in decoded, raw, or opaque paths.
func hasPathAtChar(u *url.URL) bool {
	if strings.Contains(u.Path, atChar) || strings.Contains(u.RawPath, atChar) {
		return true
	}

	return strings.Contains(u.Opaque, atChar)
}

// hasMalformedHostAuthority detects missing or credential-like hosts.
func hasMalformedHostAuthority(host string) bool {
	return host == "" || strings.Contains(host, atChar)
}

// hasMalformedPathAuthority detects path content that could conceal userinfo.
func hasMalformedPathAuthority(u *url.URL) bool {
	// A path pseudo-scheme such as "a/b://user:pass@host" can hide credentials
	// in the path instead of the authority.
	return hasPathAtChar(u) || strings.Contains(u.Path, schemeSep)
}

// hasMalformedAuthority checks host and path for ambiguous credentials.
func hasMalformedAuthority(u *url.URL) bool {
	if hasMalformedHostAuthority(u.Host) {
		return true
	}

	return hasMalformedPathAuthority(u)
}

// isLeakedUserInfo checks whether an at sign could escape authority redaction.
func isLeakedUserInfo(raw string, u *url.URL) bool {
	if !strings.Contains(raw, atChar) {
		return false
	}

	return hasMalformedAuthority(u)
}

// isAmbiguousMalformed identifies parsed forms where malformed authority or
// scheme structure could leave userinfo outside the URL's authority.
func isAmbiguousMalformed(raw string, u *url.URL) bool {
	if isMalformedHostOrScheme(raw, u) {
		return true
	}

	return isLeakedUserInfo(raw, u)
}
