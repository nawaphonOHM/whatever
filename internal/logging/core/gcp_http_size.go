/* This is the text that must appear at the top of source files. */

package core

import (
	"math"
	"strconv"
	"strings"
)

const (
	// The decimalBase is the radix for parsing byte counts and formatting duration digits.
	decimalBase = 10
)

// parseSignedSize accepts nonnegative int and int64 byte counts.
func parseSignedSize(v any) (int64, bool) {
	if n, ok := v.(int); ok {
		return int64(n), n >= 0
	}

	if n, ok := v.(int64); ok {
		return n, n >= 0
	}

	return 0, false
}

// parseUintVal rejects unsigned values that cannot fit in a signed response-size field.
func parseUintVal(u uint64) (int64, bool) {
	if u <= uint64(math.MaxInt64) {
		return int64(u), true
	}

	return 0, false
}

// parseUintSize accepts uint and uint64 byte counts that fit in int64.
func parseUintSize(v any) (int64, bool) {
	if u, ok := v.(uint); ok {
		return parseUintVal(uint64(u))
	}

	if u, ok := v.(uint64); ok {
		return parseUintVal(u)
	}

	return 0, false
}

// float64ToSize accepts only nonnegative, representable whole-byte counts.
func float64ToSize(size float64) (int64, bool) {
	if size < 0 || size >= float64(math.MaxInt64) {
		return 0, false
	}

	n := int64(size)

	return n, float64(n) == size
}

// parseFloatSize accepts representable whole-byte float32 and float64 counts.
func parseFloatSize(v any) (int64, bool) {
	if f, ok := v.(float64); ok {
		return float64ToSize(f)
	}

	if f, ok := v.(float32); ok {
		return float64ToSize(float64(f))
	}

	return 0, false
}

// parseUnsignedOrFloatSize tries supported unsigned and floating-point byte counts.
func parseUnsignedOrFloatSize(v any) (int64, bool) {
	if n, ok := parseUintSize(v); ok {
		return n, true
	}

	return parseFloatSize(v)
}

// parseNumericSize tries supported signed, unsigned, and floating-point byte counts.
func parseNumericSize(v any) (int64, bool) {
	if n, ok := parseSignedSize(v); ok {
		return n, true
	}

	return parseUnsignedOrFloatSize(v)
}

// parseStringSize accepts a whitespace-trimmed decimal integer if it is nonnegative.
func parseStringSize(s string) (int64, bool) {
	n, err := strconv.ParseInt(strings.TrimSpace(s), decimalBase, bitSize64)
	if err == nil && n >= 0 {
		return n, true
	}

	return 0, false
}

// isResponseSizeKey recognizes the supported response-size and bytes-out aliases.
func isResponseSizeKey(k string) bool {
	switch k {
	case "bytes_out", "responseSize", "response_size", "bytesOut":
		return true
	}

	return false
}

// parseResponseSize accepts supported numeric types or a decimal string as a nonnegative byte count.
func parseResponseSize(v any) (int64, bool) {
	if n, ok := parseNumericSize(v); ok {
		return n, true
	}

	if s, ok := v.(string); ok {
		return parseStringSize(s)
	}

	return 0, false
}
