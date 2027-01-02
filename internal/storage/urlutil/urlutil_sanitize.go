package urlutil

import (
	"errors"
	"net/url"
	"strings"
)

var (
	// ErrInvalidSchemelessURL identifies an ambiguous schemeless URL.
	ErrInvalidSchemelessURL = errors.New("invalid schemeless url")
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
		return nil, ErrInvalidSchemelessURL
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
