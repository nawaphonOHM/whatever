/* This is the text that must appear at the top of source files. */

package core

import (
	"math"
	"time"
)

const (
	// The maxMillisInt64 is the largest whole millisecond count representable as a duration.
	maxMillisInt64 = math.MaxInt64 / int64(time.Millisecond)
	// The maxMillisFloat is the corresponding bound for floating-point millisecond inputs.
	maxMillisFloat = float64(maxMillisInt64)
)

// isMsKey recognizes latency keys whose names explicitly specify milliseconds.
func isMsKey(k string) bool {
	return k == "latency_ms" || k == "latencyMs" || k == "latency_millis"
}

// isLatencyKey recognizes both generic and millisecond-specific latency keys.
func isLatencyKey(k string) bool {
	return k == "latency" || k == "Latency" || isMsKey(k)
}

// formatDurationVal formats a duration only if it is nonnegative.
func formatDurationVal(d time.Duration) (string, bool) {
	if d >= 0 {
		return formatDuration(d), true
	}

	return "", false
}

// formatDurationMillis rejects negative values and millisecond counts that overflow a duration.
func formatDurationMillis(n int64) (string, bool) {
	if n >= 0 && n <= maxMillisInt64 {
		return formatDuration(time.Duration(n) * time.Millisecond), true
	}

	return "", false
}

// formatUintMillis rejects unsigned millisecond counts outside the duration range.
func formatUintMillis(u uint64) (string, bool) {
	if u <= uint64(maxMillisInt64) {
		return formatDurationMillis(int64(u))
	}

	return "", false
}

// formatGCPLatencyAttr formats a latency attribute value into a standard GCP duration string.
// Key-awareness & unit policy:
//   - [time.Duration] values are formatted directly to standard GCP duration strings (<=9 fractional digits).
//   - Duration strings with units (e.g., "15ms", "0.045s", "15s", "2m3s") are parsed via [time.ParseDuration].
//   - Unitless numeric values (int, uint, float) and unitless numeric strings (e.g., 15, 15.5, "15", "15.5")
//     are consistently interpreted as milliseconds matching Gin and standard logging convention.
//   - Non-finite floats (NaN, ±Inf), negative durations/numbers, and out-of-range values are rejected
//     and preserved in the custom payload.
func formatGCPLatencyAttr(key string, v any) (string, bool) {
	if !isLatencyKey(key) {
		return "", false
	}

	return formatMsLatency(v)
}
