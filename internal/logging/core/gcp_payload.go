/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"fmt"
	"log/slog"
)

// cloneMap copies nested payload maps so derived handlers can modify them independently.
func cloneMap(m map[string]any) map[string]any {
	if m == nil {
		return make(map[string]any)
	}

	res := make(map[string]any, len(m))
	copyMapEntries(res, m)

	return res
}

// copyMapEntries recursively copies nested payload maps and shares other values.
func copyMapEntries(dst, src map[string]any) {
	for k, v := range src {
		if sub, ok := v.(map[string]any); ok {
			dst[k] = cloneMap(sub)
		} else {
			dst[k] = v
		}
	}
}

// findDisambiguatedKey finds the first unused numbered suffix for a colliding key.
func findDisambiguatedKey(target map[string]any, key string) string {
	for idx := 1; ; idx++ {
		cand := fmt.Sprintf("%s_%d", key, idx)
		if _, exists := target[cand]; !exists {
			return cand
		}
	}
}

// insertDisambiguatedLeaf retains existing values by numbering duplicate keys.
func insertDisambiguatedLeaf(target map[string]any, key string, val any) {
	if _, exists := target[key]; !exists {
		target[key] = val
		return
	}

	cand := findDisambiguatedKey(target, key)

	target[cand] = val
}

// insertLeafAttr applies replacement before inserting a leaf under its group path.
func insertLeafAttr(m map[string]any, groups []string, a slog.Attr, replace ReplaceAttrFunc) {
	attr, ok := applyReplace(groups, a, replace)
	if !ok {
		return
	}

	target := navigateToGroup(m, groups)
	subGroups := cloneGroups(groups, attr.Key)
	val := resolveAttrValue(subGroups, attr.Value, replace)
	insertDisambiguatedLeaf(target, attr.Key, val)
}

// mergeGroupIntoTarget merges matching maps or disambiguates a collision with a non-map value.
func mergeGroupIntoTarget(target map[string]any, key string, subMap map[string]any) {
	existing, exists := target[key]
	if !exists {
		target[key] = subMap
		return
	}

	if existingMap, ok := existing.(map[string]any); ok {
		mergeMaps(existingMap, subMap)

		return
	}

	cand := findDisambiguatedKey(target, key)

	target[cand] = subMap
}

// insertGroupAttr inlines unnamed groups and inserts nonempty named groups into the payload.
func insertGroupAttr(payload map[string]any, groups []string, attr slog.Attr, replace ReplaceAttrFunc) {
	val := attr.Value.Resolve()
	if attr.Key == "" {
		addAttrsToMap(payload, groups, val.Group(), replace)

		return
	}

	subGroups := cloneGroups(groups, attr.Key)
	subMap := groupToMap(subGroups, val.Group(), replace)
	if len(subMap) > 0 {
		target := navigateToGroup(payload, groups)
		mergeGroupIntoTarget(target, attr.Key, subMap)
	}
}

// addAttrsToMap resolves attributes and inserts their group or leaf values into the payload.
func addAttrsToMap(payload map[string]any, groups []string, attrs []slog.Attr, replace ReplaceAttrFunc) {
	for i := range attrs {
		a := attrs[i]
		val := a.Value.Resolve()
		if val.Kind() == slog.KindGroup {
			insertGroupAttr(payload, groups, a, replace)
		} else {
			insertLeafAttr(payload, groups, a, replace)
		}
	}
}
