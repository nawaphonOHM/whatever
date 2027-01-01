/* This is the text that must appear at the top of source files. */

package core

import (
	"log/slog"
	"slices"
)

// mapToAttrs sorts keys so extracting an explicit map has deterministic attribute order.
func mapToAttrs(values map[string]any) []slog.Attr {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	attrs := make([]slog.Attr, 0, len(keys))
	for _, k := range keys {
		attrs = append(attrs, slog.Any(k, values[k]))
	}

	return attrs
}

// appendLeftoverStr retains a nonempty deferred URL component as an attribute.
func appendLeftoverStr(remaining *[]slog.Attr, key, val string) {
	if val != "" {
		*remaining = append(*remaining, slog.String(key, val))
	}
}

// finalizeExplicitURL preserves path and query as leftovers when a request URL already exists.
func finalizeExplicitURL(req *HttpRequest, pathVal, queryVal string, leftovers *[]slog.Attr) {
	if pathVal != "" && req.RequestURL == "" {
		req.RequestURL = composeURL(pathVal, queryVal)
		return
	}

	appendLeftoverStr(leftovers, "path", pathVal)
	appendLeftoverStr(leftovers, "query", queryVal)
}

// processExplicitSubAttrs extracts recognized fields and returns unconsumed attributes.
// Deferred path and query values may be appended after the other leftovers.
func processExplicitSubAttrs(req *HttpRequest, attrs []slog.Attr) []slog.Attr {
	var (
		explicitPath, explicitQuery string
		explicitMs                  bool
	)

	ctx := httpAttrContext{pathVal: &explicitPath, queryVal: &explicitQuery, latencyFromMs: &explicitMs}
	leftovers := make([]slog.Attr, 0, len(attrs))

	for index := range attrs {
		if !applyHTTPAttr(req, attrs[index], &ctx) {
			leftovers = append(leftovers, attrs[index])
		}
	}

	finalizeExplicitURL(req, explicitPath, explicitQuery, &leftovers)

	return leftovers
}

// leftoversToAny converts remaining attributes to arguments accepted by [slog.Group].
func leftoversToAny(attrs []slog.Attr) []any {
	res := make([]any, 0, len(attrs))
	for index := range attrs {
		res = append(res, attrs[index])
	}

	return res
}

// resolveExplicitAttrs accepts a slog group or an HTTP struct or map represented as a value.
// The caller resolves any LogValuer before passing the value here.
func resolveExplicitAttrs(val slog.Value) ([]slog.Attr, bool) {
	if val.Kind() == slog.KindGroup {
		return val.Group(), true
	}

	return explicitValToAttrs(val.Any())
}

// parseExplicitHTTPAttr extracts recognized fields and retains unconsumed attributes in their group.
func parseExplicitHTTPAttr(req *HttpRequest, attr slog.Attr) (bool, *slog.Attr) {
	subAttrs, ok := resolveExplicitAttrs(attr.Value.Resolve())
	if !ok {
		return false, nil
	}

	leftovers := processExplicitSubAttrs(req, subAttrs)
	if len(leftovers) == 0 {
		return true, nil
	}

	leftoverGroup := slog.Group(attr.Key, leftoversToAny(leftovers)...)

	return true, &leftoverGroup
}
