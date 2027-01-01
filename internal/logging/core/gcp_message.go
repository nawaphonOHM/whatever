/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"encoding/json"
	"strings"
)

type (
	// MixedMessage represents a structured log message containing both a string header and parsed JSON content.
	MixedMessage struct {
		Header  string          `json:"header"`
		Content json.RawMessage `json:"content"`
	}
)

const (
	// minCandidateLen: This is the shortest possible JSON object or array.
	minCandidateLen = 2
)

// ParseGCPMessage detects valid JSON object/array messages or mixed string+JSON messages,
// or returns the plain string.
func ParseGCPMessage(msg string) any {
	if raw, ok := parsePureJSON(strings.TrimSpace(msg)); ok {
		return raw
	}

	if mixed, ok := parseMixedMessage(msg); ok {
		return mixed
	}

	return msg
}

// isObjectOrArray reports whether the boundary bytes match an object or array.
func isObjectOrArray(first, last byte) bool {
	if first == '{' {
		return last == '}'
	}

	if first == '[' {
		return last == ']'
	}

	return false
}

// isJSONCandidate checks whether a string has object or array boundaries.
func isJSONCandidate(s string) bool {
	if len(s) < minCandidateLen {
		return false
	}

	return isObjectOrArray(s[0], s[len(s)-1])
}

// parsePureJSON accepts a complete JSON object or array.
func parsePureJSON(s string) (json.RawMessage, bool) {
	if isJSONCandidate(s) && json.Valid([]byte(s)) {
		return json.RawMessage(s), true
	}

	return nil, false
}
