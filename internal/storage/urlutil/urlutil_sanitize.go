// This is the text that must appear at the top of source files.

package urlutil

import (
	"errors"
	"net/url"
	"strings"
)

// sanitizeParsedURL removes credentials and request-specific URL components.
func sanitizeParsedURL(u *url.URL) {
	u.User = nil
	u.RawQuery = ""
	u.Fragment = ""
	u.RawFragment = ""
}

// parseSchemelessURL supplies a temporary scheme to parse an authority.
func parseSchemelessURL(raw string) (*url.URL, error) {
	if strings.HasPrefix(raw, "/") && strings.Contains(raw, atChar) {
		return nil, errors.New("invalid schemeless url")
	}

	return url.Parse(defaultSchemePrefix + raw)
}

// stripDefaultScheme removes the scheme introduced for parsing.
func stripDefaultScheme(res string) string {
	if after, found := strings.CutPrefix(res, defaultSchemePrefix); found {
		return after
	}

	return strings.TrimPrefix(res, "https:")
}

// sanitizeSchemelessURL redacts a schemeless URL or returns the safe placeholder.
func sanitizeSchemelessURL(raw string) string {
	u, err := parseSchemelessURL(raw)
	if err != nil {
		return UnparseableURLPlaceholder
	}

	if isAmbiguousMalformed(raw, u) {
		return UnparseableURLPlaceholder
	}

	sanitizeParsedURL(u)

	return stripDefaultScheme(u.String())
}

// sanitizeAbsoluteURL redacts an absolute URL or returns the safe placeholder.
func sanitizeAbsoluteURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return UnparseableURLPlaceholder
	}

	if isAmbiguousMalformed(raw, u) {
		return UnparseableURLPlaceholder
	}

	sanitizeParsedURL(u)

	return u.String()
}
