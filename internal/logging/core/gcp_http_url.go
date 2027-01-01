/* This is the text that must appear at the top of source files. */

package core

import (
	"net/url"
)

// parsedEscapedPath returns the URL's escaped path, or an empty string when no path is set.
func parsedEscapedPath(u *url.URL) string {
	if u.RawPath != "" || u.Path != "" {
		return u.EscapedPath()
	}

	return ""
}

// parseURLPath returns only the escaped path component, or an empty string on parse failure.
func parseURLPath(p string) string {
	u, err := url.Parse(p)
	if err != nil {
		return ""
	}

	return parsedEscapedPath(u)
}

// escapePath retains valid existing path escapes and escapes raw input when no parsed path is available.
func escapePath(path string) string {
	if path == "" {
		return ""
	}

	if res := parseURLPath(path); res != "" {
		return res
	}

	return (&url.URL{Path: path}).EscapedPath()
}

// composeURL escapes the path and appends the query verbatim when present.
func composeURL(pathVal, queryVal string) string {
	escapedPath := escapePath(pathVal)
	if queryVal != "" {
		return escapedPath + "?" + queryVal
	}

	return escapedPath
}

// assignComposedURL permits a query-only URL when no path is available.
func assignComposedURL(req *HttpRequest, pathVal, queryVal string) {
	if pathVal != "" {
		req.RequestURL = composeURL(pathVal, queryVal)
		return
	}

	if queryVal != "" {
		req.RequestURL = "?" + queryVal
	}
}

// finalizeRequestURL uses path and query only when no request URL was already extracted.
func finalizeRequestURL(req *HttpRequest, pathVal, queryVal string) {
	if req.RequestURL != "" {
		return
	}

	assignComposedURL(req, pathVal, queryVal)
}
