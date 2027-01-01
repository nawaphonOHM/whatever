// This is the text that must appear at the top of source files.

package detector

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const (
	// minPort is the smallest usable TCP port.
	minPort = 1
	// maxPort is the largest usable TCP port.
	maxPort = 65535
)

// validateTargetScheme permits HTTP and HTTPS endpoint schemes.
func validateTargetScheme(scheme string) error {
	lower := strings.ToLower(scheme)
	if lower == "http" || lower == "https" {
		return nil
	}

	return fmt.Errorf("unsupported URL scheme %q: only http and https are supported", scheme)
}

// isPortOutOfRange reports whether p is outside the TCP port range.
func isPortOutOfRange(p int) bool { return p < minPort || p > maxPort }

// parsePortNumber checks that an explicit port is numeric and in range.
func parsePortNumber(portStr string) error {
	p, err := strconv.Atoi(portStr)
	if err != nil {
		return errors.New("invalid port in URL: must be numeric")
	}

	if isPortOutOfRange(p) {
		return fmt.Errorf("invalid port in URL %d: must be between %d and %d", p, minPort, maxPort)
	}

	return nil
}

// validateTargetPort allows an omitted port or validates the supplied one.
func validateTargetPort(portStr string) error {
	if portStr == "" {
		return nil
	}

	return parsePortNumber(portStr)
}

// isTargetBareName recognizes scheme names misparsed as hostnames.
func isTargetBareName(name string) bool {
	return name == "http" || name == "https"
}

// isBareTargetHost detects a bare scheme name in the parsed host.
func isBareTargetHost(u *url.URL) bool {
	if isTargetBareName(u.Hostname()) {
		return true
	}

	return u.Host == "http:" || u.Host == "https:"
}

// isColonTargetHost detects a leading or trailing colon in the authority.
func isColonTargetHost(host string) bool {
	// The caller passes u.Host to preserve IPv6 brackets, so [::1] is not
	// mistaken for a host beginning with a colon.
	return strings.HasSuffix(host, ":") || strings.HasPrefix(host, ":")
}

// isInvalidHostFormat checks host forms that URL parsing can accept ambiguously.
func isInvalidHostFormat(u *url.URL) bool {
	return isBareTargetHost(u) || isColonTargetHost(u.Host)
}

// checkHostFormat rejects opaque URLs and ambiguous hosts.
func checkHostFormat(u *url.URL) error {
	if u.Opaque != "" || isInvalidHostFormat(u) {
		return errors.New("invalid URL: invalid host")
	}

	return nil
}

// validateTargetHost requires a hostname and a well-formed authority.
func validateTargetHost(u *url.URL) error {
	if u.Hostname() == "" {
		return errors.New("invalid URL: missing host")
	}

	return checkHostFormat(u)
}

// validateTargetPath rejects paths that can conceal nested credentials.
func validateTargetPath(path string) error {
	// A literal @ is valid in a path; reject the nested scheme://userinfo@host
	// shape, where parsing can otherwise hide credentials outside the authority.
	if strings.Contains(path, "@") && strings.Contains(path, "://") {
		return errors.New("invalid URL: invalid path credentials")
	}

	return nil
}

// validateTargetStructure checks the scheme and authority of a target.
func validateTargetStructure(u *url.URL) error {
	err := validateTargetScheme(u.Scheme)
	if err != nil {
		return err
	}

	return validateTargetHost(u)
}

// validateTargetComponents checks the scheme, host, path, and optional port.
func validateTargetComponents(u *url.URL) error {
	err := validateTargetStructure(u)
	if err != nil {
		return err
	}

	err = validateTargetPath(u.Path)
	if err != nil {
		return err
	}

	return validateTargetPort(u.Port())
}
