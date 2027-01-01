/* This is the text that must appear at the top of source files. */

package core

import (
	"math"
	"strconv"
	"time"
)

const (
	// The nanosPerMilli is the conversion factor from milliseconds to nanoseconds.
	nanosPerMilli = 1e6
	// The nanosDigitCount is the number of decimal digits in a fractional second at nanosecond precision.
	nanosDigitCount = 9
	// The nanosLastIndex is the final index in the fractional-second digit buffer.
	nanosLastIndex = nanosDigitCount - 1
)

// formatNanosDigits produces nine zero-padded decimal digits for a nanosecond fraction.
func formatNanosDigits(nanos int64) [nanosDigitCount]byte {
	rem := nanos

	var buf [nanosDigitCount]byte

	for i := nanosLastIndex; i >= 0; i-- {
		buf[i] = byte('0' + rem%decimalBase)

		rem /= decimalBase
	}

	return buf
}

// formatNanosFraction removes trailing zeros from the nine-digit nanosecond fraction.
func formatNanosFraction(nanos int64) string {
	buf := formatNanosDigits(nanos)
	end := nanosLastIndex
	for end >= 0 && buf[end] == '0' {
		end--
	}

	return string(buf[:end+1])
}

// formatDuration renders a nonnegative duration as seconds with an optional fractional part.
func formatDuration(d time.Duration) string {
	sec := int64(d / time.Second)
	nanos := int64(d % time.Second)
	if nanos == 0 {
		return strconv.FormatInt(sec, decimalBase) + durationSuffix
	}

	return strconv.FormatInt(sec, decimalBase) + "." + formatNanosFraction(nanos) + durationSuffix
}

// isNonNegative checks the inclusive bounds used for floating-point millisecond values.
func isNonNegative(f, maxVal float64) bool {
	return f >= 0 && f <= maxVal
}

// isFiniteFloat rejects NaN and either infinity.
func isFiniteFloat(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

// isFiniteNonNegativeFloat accepts finite values between zero and maxVal, inclusive.
func isFiniteNonNegativeFloat(f, maxVal float64) bool {
	return isNonNegative(f, maxVal) && isFiniteFloat(f)
}

// parseDurationString accepts nonnegative strings understood by [time.ParseDuration].
func parseDurationString(s string) (string, bool) {
	d, err := time.ParseDuration(s)
	if err == nil && d >= 0 {
		return formatDuration(d), true
	}

	return "", false
}
