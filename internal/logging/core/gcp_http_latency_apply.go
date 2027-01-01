/* This is the text that must appear at the top of source files. */

package core

import (
	"log/slog"
)

// applyMsLatency consumes a millisecond-key value even when an existing latency takes precedence.
// When it sets the value, latencyFromMs records that a non-millisecond key may replace it.
func applyMsLatency(req *HttpRequest, lat string, latencyFromMs *bool) bool {
	if req.Latency == "" {
		req.Latency = lat

		if latencyFromMs != nil {
			*latencyFromMs = true
		}
	}

	return true
}

// tryUpgradeLatency lets a non-millisecond-key value replace one extracted from a millisecond key.
func tryUpgradeLatency(req *HttpRequest, lat string, latencyFromMs *bool) bool {
	if latencyFromMs == nil || !*latencyFromMs {
		return false
	}

	req.Latency = lat
	*latencyFromMs = false

	return true
}

// applyDurationLatency sets an empty latency or replaces one obtained from a millisecond key.
func applyDurationLatency(req *HttpRequest, lat string, latencyFromMs *bool) bool {
	if req.Latency == "" {
		req.Latency = lat
		return true
	}

	return tryUpgradeLatency(req, lat, latencyFromMs)
}

// setLatency resolves and formats an attribute before applying the key-specific precedence rules.
func setLatency(req *HttpRequest, a slog.Attr, latencyFromMs *bool) bool {
	lat, ok := formatGCPLatencyAttr(a.Key, a.Value.Resolve().Any())
	if !ok {
		return false
	}

	if isMsKey(a.Key) {
		return applyMsLatency(req, lat, latencyFromMs)
	}

	return applyDurationLatency(req, lat, latencyFromMs)
}

// applyLatencyAttr consumes recognized latency attributes when their values can be applied.
func applyLatencyAttr(req *HttpRequest, a slog.Attr, latencyFromMs *bool) bool {
	if !isLatencyKey(a.Key) {
		return false
	}

	return setLatency(req, a, latencyFromMs)
}
