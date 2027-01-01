/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"encoding/json"
	"strings"
)

// parseCandidateJSON combines a header and valid JSON payload.
func parseCandidateJSON(headerPart string, jsonPart []byte) (MixedMessage, bool) {
	if !validJSONCandidate(jsonPart) {
		return MixedMessage{}, false
	}

	return MixedMessage{
		Header:  headerPart,
		Content: jsonPart,
	}, true
}

// validJSONCandidate checks the boundaries and syntax of a JSON payload.
func validJSONCandidate(jsonPart []byte) bool {
	if len(jsonPart) < minCandidateLen {
		return false
	}

	if !isObjectOrArray(jsonPart[0], jsonPart[len(jsonPart)-1]) {
		return false
	}

	return json.Valid(jsonPart)
}

// isCandidateBoundary identifies an opening object or array delimiter.
func isCandidateBoundary(b byte) bool {
	return b == '{' || b == '['
}

// tryCandidateAt attempts to parse a JSON payload beginning at idx.
func tryCandidateAt(msg string, msgBytes []byte, idx int) (MixedMessage, bool) {
	if !isCandidateBoundary(msgBytes[idx]) {
		return MixedMessage{}, false
	}

	headerPart := strings.TrimSpace(msg[:idx])
	if headerPart == "" {
		return MixedMessage{}, false
	}

	return parseCandidateJSON(headerPart, msgBytes[idx:])
}

// parseMixedMessage finds a JSON payload following a nonempty header.
func parseMixedMessage(msg string) (MixedMessage, bool) {
	trimmed := strings.TrimSpace(msg)
	if !hasMixedJSONBoundary(trimmed) {
		return MixedMessage{}, false
	}

	return scanMixedMessage(trimmed)
}

// hasMixedJSONBoundary checks for a possible closing JSON delimiter.
func hasMixedJSONBoundary(msg string) bool {
	if len(msg) < minCandidateLen {
		return false
	}

	return isClosingBoundary(msg[len(msg)-1])
}

// scanMixedMessage tries each possible opening delimiter in order.
func scanMixedMessage(msg string) (MixedMessage, bool) {
	msgBytes := []byte(msg)
	for i := range msgBytes {
		if mixed, ok := tryCandidateAt(msg, msgBytes, i); ok {
			return mixed, true
		}
	}

	return MixedMessage{}, false
}

// isClosingBoundary identifies an object or array closing delimiter.
func isClosingBoundary(b byte) bool {
	return b == '}' || b == ']'
}
