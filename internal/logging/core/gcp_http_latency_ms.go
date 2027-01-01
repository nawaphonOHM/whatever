/* This is the text that must appear at the top of source files. */

package core

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// formatMsSigned accepts int and int64 values as whole milliseconds.
func formatMsSigned(v any) (string, bool) {
	if n, ok := v.(int); ok {
		return formatDurationMillis(int64(n))
	}

	if n, ok := v.(int64); ok {
		return formatDurationMillis(n)
	}

	return "", false
}

// formatMsUint accepts uint and uint64 values as whole milliseconds.
func formatMsUint(v any) (string, bool) {
	if u, ok := v.(uint); ok {
		return formatUintMillis(uint64(u))
	}

	if u, ok := v.(uint64); ok {
		return formatUintMillis(u)
	}

	return "", false
}

// formatFloatMillis rounds fractional milliseconds to the nearest nanosecond.
func formatFloatMillis(ms float64) (string, bool) {
	if !isFiniteNonNegativeFloat(ms, maxMillisFloat) {
		return "", false
	}

	ns := math.Round(ms * nanosPerMilli)

	return formatDuration(time.Duration(ns)), true
}

// formatMsFloat accepts float32 and float64 millisecond values.
func formatMsFloat(v any) (string, bool) {
	if f, ok := v.(float64); ok {
		return formatFloatMillis(f)
	}

	if f, ok := v.(float32); ok {
		return formatFloatMillis(float64(f))
	}

	return "", false
}

// parseMsFloatString parses a unitless floating-point millisecond count and formats it.
func parseMsFloatString(s string) (string, bool) {
	f, err := strconv.ParseFloat(s, bitSize64)
	if err == nil {
		return formatFloatMillis(f)
	}

	return "", false
}

// parseMsStringLatency accepts duration strings with units and treats unitless numbers as milliseconds.
func parseMsStringLatency(s string) (string, bool) {
	trimmed := strings.TrimSpace(s)
	if res, ok := parseDurationString(trimmed); ok {
		return res, true
	}

	return parseMsFloatString(trimmed)
}

// formatMsDuration handles duration values and strings before numeric millisecond conversion.
func formatMsDuration(v any) (string, bool) {
	if d, ok := v.(time.Duration); ok {
		return formatDurationVal(d)
	}

	if s, ok := v.(string); ok {
		return parseMsStringLatency(s)
	}

	return "", false
}

// formatMsNumeric formats supported signed, unsigned, or floating-point millisecond values.
func formatMsNumeric(value any) (string, bool) {
	if res, ok := formatMsSigned(value); ok {
		return res, true
	}

	if res, ok := formatMsUint(value); ok {
		return res, true
	}

	return formatMsFloat(value)
}

// formatMsLatency handles durations and strings first, then supported numeric millisecond values.
func formatMsLatency(v any) (string, bool) {
	if res, ok := formatMsDuration(v); ok {
		return res, true
	}

	return formatMsNumeric(v)
}
