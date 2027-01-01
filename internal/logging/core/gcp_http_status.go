/* This is the text that must appear at the top of source files. */

package core

import (
	"strconv"
	"strings"
)

const (
	// The minHTTPStatus is the lowest accepted HTTP status code.
	minHTTPStatus = 100
	// The maxHTTPStatus is the highest accepted HTTP status code.
	maxHTTPStatus = 599
)

// isValidStatusRange checks the inclusive bounds for an integer HTTP status.
func isValidStatusRange(n int) bool {
	return n >= minHTTPStatus && n <= maxHTTPStatus
}

// parseSignedStatus accepts int or int64 values within the HTTP status range.
func parseSignedStatus(v any) (int, bool) {
	if n, ok := v.(int); ok {
		return n, isValidStatusRange(n)
	}

	if n, ok := v.(int64); ok {
		return parseInt64Status(n)
	}

	return 0, false
}

// parseInt64Status checks the range before converting an int64 status.
func parseInt64Status(n int64) (int, bool) {
	if n < minHTTPStatus || n > maxHTTPStatus {
		return 0, false
	}

	return int(n), true
}

// parseUintStatus accepts uint or uint64 values within the HTTP status range.
func parseUintStatus(v any) (int, bool) {
	if u, ok := v.(uint); ok {
		return parseUint64Status(uint64(u))
	}

	if u, ok := v.(uint64); ok {
		return parseUint64Status(u)
	}

	return 0, false
}

// parseUint64Status checks the range before converting a uint64 status.
func parseUint64Status(u uint64) (int, bool) {
	if u < minHTTPStatus || u > maxHTTPStatus {
		return 0, false
	}

	return int(u), true
}

// isStatusInRange checks the inclusive status bounds before a float is converted to int.
func isStatusInRange(f float64) bool {
	return f >= minHTTPStatus && f <= maxHTTPStatus
}

// parseFloatStatus accepts only float64 values representing whole status codes in range.
func parseFloatStatus(v any) (int, bool) {
	if f, ok := v.(float64); ok && isStatusInRange(f) {
		n := int(f)
		return n, float64(n) == f
	}

	return 0, false
}

// parseNumericStatus tries the supported signed, unsigned, and floating-point status types.
func parseNumericStatus(value any) (int, bool) {
	if n, ok := parseSignedStatus(value); ok {
		return n, true
	}

	if n, ok := parseUintStatus(value); ok {
		return n, true
	}

	return parseFloatStatus(value)
}

// parseStringStatus accepts a whitespace-trimmed decimal status in the configured HTTP range.
func parseStringStatus(s string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err == nil && isValidStatusRange(n) {
		return n, true
	}

	return 0, false
}

// isStatusKey recognizes the supported status-code aliases.
func isStatusKey(k string) bool {
	return k == "status" || k == "status_code" || k == "statusCode"
}

// parseHTTPStatus accepts supported numeric types and decimal strings as HTTP status codes.
func parseHTTPStatus(v any) (int, bool) {
	if n, ok := parseNumericStatus(v); ok {
		return n, true
	}

	if s, ok := v.(string); ok {
		return parseStringStatus(s)
	}

	return 0, false
}
