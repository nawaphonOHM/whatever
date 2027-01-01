// This is the text that must appear at the top of source files.

package detector

import (
	"errors"
	"net/url"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/urlutil"
)

// ParseTarget validates raw target string and returns parsed URL with non-empty host and valid scheme and port.
func ParseTarget(target string) (*url.URL, error) {
	err := checkTargetRaw(target)
	if err != nil {
		return nil, err
	}

	u, err := parseRawURL(target)
	if err != nil {
		return nil, err
	}

	return u, validateTargetComponents(u)
}

// checkTargetRawBasic rejects empty targets and whitespace before parsing.
func checkTargetRawBasic(target string) error {
	if target == "" {
		return errors.New("invalid URL: empty target")
	}

	if strings.ContainsAny(target, " \t\r\n") {
		return errors.New("invalid URL: contains whitespace")
	}

	return nil
}

// hasLeadingSlash identifies ambiguous path and protocol-relative inputs.
func hasLeadingSlash(target string) bool {
	return strings.HasPrefix(target, "/") || strings.HasPrefix(target, "\\")
}

// checkTargetRawPrefixes rejects malformed scheme and path prefixes.
func checkTargetRawPrefixes(target string) error {
	if hasLeadingSlash(target) {
		return errors.New("invalid URL: leading slash")
	}

	if urlutil.HasSchemeSingleSlash(target) {
		return errors.New("invalid URL: invalid scheme format")
	}

	return nil
}

// checkTargetRaw validates the raw target before adding a default scheme.
func checkTargetRaw(target string) error {
	err := checkTargetRawBasic(target)
	if err != nil {
		return err
	}

	return checkTargetRawPrefixes(target)
}

// normalizeTargetScheme supplies HTTPS for schemeless targets.
func normalizeTargetScheme(target string) string {
	if !urlutil.HasSchemePrefix(target) {
		return "https://" + target
	}

	return target
}

// parseRawURL parses a target without exposing its contents in parse errors.
func parseRawURL(target string) (*url.URL, error) {
	raw := normalizeTargetScheme(target)

	u, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("invalid URL format")
	}

	return u, nil
}
