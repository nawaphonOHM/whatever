/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"log/slog"
	"math"
	"strconv"
	"time"
)

const (
	// floatPrecisionBits selects float64 formatting for non-finite value diagnostics.
	floatPrecisionBits = 64
)

// resolveErrorValue handles error values, including typed nil errors, before ordinary conversion.
func resolveErrorValue(val slog.Value) (any, bool) {
	err, ok := val.Any().(error)
	if !ok {
		return nil, false
	}

	if isTypedNil(err) {
		return nil, true
	}

	return formatErrorObject(err, val.Any())
}

// formatFloatKind converts non-finite floats to the diagnostic used for unsupported JSON values.
func formatFloatKind(val slog.Value) (any, bool) {
	f := val.Float64()
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "!ERROR:json: unsupported value: " + strconv.FormatFloat(f, 'g', -1, floatPrecisionBits), true
	}

	return nil, false
}

// formatTemporalKind formats time and duration values while preserving other kinds for later processing.
func formatTemporalKind(val slog.Value) (any, bool) {
	if val.Kind() == slog.KindTime {
		return val.Time().Format(time.RFC3339Nano), true
	}

	if val.Kind() == slog.KindDuration {
		return val.Duration().String(), true
	}

	return nil, false
}

// formatSpecialKind handles temporal and non-finite float values that need custom output.
func formatSpecialKind(val slog.Value) (any, bool) {
	if res, ok := formatTemporalKind(val); ok {
		return res, true
	}

	if val.Kind() == slog.KindFloat64 {
		return formatFloatKind(val)
	}

	return nil, false
}

// resolveLeafValue prioritizes errors and special kinds before ordinary value conversion.
func resolveLeafValue(val slog.Value) any {
	if errVal, ok := resolveErrorValue(val); ok {
		return errVal
	}

	if formatted, ok := formatSpecialKind(val); ok {
		return formatted
	}

	return resolveOrdinaryValue(val)
}

// resolveOrdinaryValue safely marshals arbitrary values and unwraps other slog values.
func resolveOrdinaryValue(val slog.Value) any {
	if val.Kind() == slog.KindAny {
		return safeMarshalValue(val.Any())
	}

	return val.Any()
}

// resolveAttrValue resolves a slog value and recursively converts any resulting group.
func resolveAttrValue(groups []string, v slog.Value, replace ReplaceAttrFunc) any {
	val := v.Resolve()
	if val.Kind() == slog.KindGroup {
		return groupToMap(groups, val.Group(), replace)
	}

	return resolveLeafValue(val)
}
