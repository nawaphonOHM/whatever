/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"fmt"
	"slices"
)

// isReservedKey identifies entry fields that payload attributes must not overwrite.
func isReservedKey(key string) bool {
	switch key {
	case "severity", "timestamp", "message", "httpRequest":
		return true
	}

	return false
}

// sortedPayloadKeys gives collision handling a deterministic iteration order.
func sortedPayloadKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	return keys
}

// isKeyOccupied checks both existing fields and payload keys awaiting insertion.
func isKeyOccupied(m, payload map[string]any, k string) bool {
	if _, ok := m[k]; ok {
		return true
	}

	_, ok := payload[k]

	return ok
}

// findIndexedFreeKey finds the first unused numbered custom key in either map.
func findIndexedFreeKey(m, payload map[string]any, key string) string {
	for idx := 1; ; idx++ {
		cand := fmt.Sprintf("custom_%s_%d", key, idx)
		if !isKeyOccupied(m, payload, cand) {
			return cand
		}
	}
}

// findFreeKey prefers the unnumbered custom key before trying numbered variants.
func findFreeKey(m, payload map[string]any, key string) string {
	cand := "custom_" + key
	if !isKeyOccupied(m, payload, cand) {
		return cand
	}

	return findIndexedFreeKey(m, payload, key)
}

// mergeReservedPayloadKey preserves a reserved payload value under a free custom key.
func mergeReservedPayloadKey(m, payload map[string]any, k string) {
	freeKey := findFreeKey(m, payload, k)

	m[freeKey] = payload[k]
}

// mergeNonReservedKeys inserts ordinary payload fields before reserved collisions.
func mergeNonReservedKeys(m, payload map[string]any, keys []string) {
	for _, k := range keys {
		if !isReservedKey(k) {
			m[k] = payload[k]
		}
	}
}

// mergeReservedKeys relocates reserved payload fields without overwriting existing keys.
func mergeReservedKeys(m, payload map[string]any, keys []string) {
	for _, k := range keys {
		if isReservedKey(k) {
			mergeReservedPayloadKey(m, payload, k)
		}
	}
}

// mergePayload preserves reserved fields and moves colliding payload keys to free custom keys.
func mergePayload(m, payload map[string]any) {
	keys := sortedPayloadKeys(payload)
	mergeNonReservedKeys(m, payload, keys)
	mergeReservedKeys(m, payload, keys)
}
