/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"log/slog"
)

// cloneGroups copies the group path and appends next unless it is empty.
func cloneGroups(groups []string, next string) []string {
	if next == "" {
		res := make([]string, 0, len(groups))

		res = append(res, groups...)

		return res
	}

	res := make([]string, 0, len(groups)+1)

	res = append(res, groups...)
	res = append(res, next)

	return res
}

// getOrCreateGroup returns a nested map, replacing any non-map value at the group key.
func getOrCreateGroup(curr map[string]any, group string) map[string]any {
	if next, ok := curr[group].(map[string]any); ok {
		return next
	}

	next := make(map[string]any)

	curr[group] = next

	return next
}

// navigateToGroup creates missing maps along a group path, ignoring empty names.
func navigateToGroup(m map[string]any, groups []string) map[string]any {
	curr := m
	for _, g := range groups {
		if g != "" {
			curr = getOrCreateGroup(curr, g)
		}
	}

	return curr
}

// applyReplace applies an optional replacement and rejects attributes with empty keys.
func applyReplace(groups []string, a slog.Attr, replace ReplaceAttrFunc) (slog.Attr, bool) {
	res := a
	if replace != nil {
		res = replace(groups, a)
	}

	return res, res.Key != ""
}

// addGroupAttrToMap inlines unnamed groups or merges nonempty named groups into a group map.
func addGroupAttrToMap(res map[string]any, groups []string, attr slog.Attr, replace ReplaceAttrFunc) {
	val := attr.Value.Resolve()
	if attr.Key == "" {
		addAttrsToMap(res, groups, val.Group(), replace)

		return
	}

	subGroups := cloneGroups(groups, attr.Key)
	subMap := groupToMap(subGroups, val.Group(), replace)
	if len(subMap) > 0 {
		mergeGroupIntoTarget(res, attr.Key, subMap)
	}
}

// addLeafAttrToMap inserts a replaced leaf into a group map, disambiguating duplicate keys.
func addLeafAttrToMap(res map[string]any, groups []string, a slog.Attr, replace ReplaceAttrFunc) {
	attr, ok := applyReplace(groups, a, replace)
	if !ok {
		return
	}

	subGroups := cloneGroups(groups, attr.Key)
	val := resolveAttrValue(subGroups, attr.Value, replace)
	insertDisambiguatedLeaf(res, attr.Key, val)
}

// mergeMapEntry recursively merges maps and disambiguates duplicate leaf values.
func mergeMapEntry(dst map[string]any, k string, value any) {
	if subSrc, ok := value.(map[string]any); ok {
		mergeGroupIntoTarget(dst, k, subSrc)
	} else if _, exists := dst[k]; !exists {
		dst[k] = value
	} else {
		cand := findDisambiguatedKey(dst, k)

		dst[cand] = value
	}
}

// mergeMaps adds source entries to the destination using payload collision rules.
func mergeMaps(dst, src map[string]any) {
	for k, v := range src {
		mergeMapEntry(dst, k, v)
	}
}

// groupToMap resolves and converts group attributes to a nested payload map.
func groupToMap(groups []string, attrs []slog.Attr, replace ReplaceAttrFunc) map[string]any {
	res := make(map[string]any, len(attrs))
	for i := range attrs {
		a := attrs[i]
		val := a.Value.Resolve()
		if val.Kind() == slog.KindGroup {
			addGroupAttrToMap(res, groups, a, replace)
		} else {
			addLeafAttrToMap(res, groups, a, replace)
		}
	}

	return res
}
