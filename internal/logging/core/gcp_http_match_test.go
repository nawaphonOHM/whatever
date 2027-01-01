/* This is the text that must appear at the top of source files. */

package core_test

import (
	"bytes"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// The testDecimalBase is the radix used to format integers when matching JSON numbers.
	testDecimalBase = 10
)

// parseLogMapNumbers retains JSON numbers as text so large integers are not rounded through float64.
func parseLogMapNumbers(t *testing.T, data []byte) map[string]any {
	t.Helper()

	var entry map[string]any

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()

	err := dec.Decode(&entry)
	require.NoError(t, err)

	return entry
}

// matchSigned compares JSON number text with a signed integer expectation when supported.
func matchSigned(t *testing.T, expected any, num json.Number) bool {
	t.Helper()

	if n, ok := expected.(int64); ok {
		assert.Equal(t, strconv.FormatInt(n, testDecimalBase), num.String())

		return true
	}

	if n, ok := expected.(int); ok {
		assert.Equal(t, strconv.Itoa(n), num.String())

		return true
	}

	return false
}

// matchUnsigned compares JSON number text with a uint64 expectation when supported.
func matchUnsigned(t *testing.T, expected any, num json.Number) bool {
	t.Helper()

	if u, ok := expected.(uint64); ok {
		assert.Equal(t, strconv.FormatUint(u, testDecimalBase), num.String())

		return true
	}

	return false
}

// matchFloatNumber compares a JSON number numerically when the expectation is float64.
func matchFloatNumber(t *testing.T, expected any, num json.Number) bool {
	t.Helper()

	if exp, ok := expected.(float64); ok {
		f, err := num.Float64()
		require.NoError(t, err)
		assert.InDelta(t, exp, f, 0)

		return true
	}

	return false
}

// matchIntegerNumber dispatches exact JSON number text comparisons for supported integers.
func matchIntegerNumber(t *testing.T, expected any, num json.Number) bool {
	t.Helper()

	return matchSigned(t, expected, num) || matchUnsigned(t, expected, num)
}

// matchJSONNumber compares integer text exactly, float values numerically, and other values as text.
func matchJSONNumber(t *testing.T, expected any, num json.Number) {
	t.Helper()

	if matchIntegerNumber(t, expected, num) {
		return
	}

	if matchFloatNumber(t, expected, num) {
		return
	}

	assert.Equal(t, expected, num.String())
}

// matchPreservedDuration compares a duration to its string representation in the custom payload.
func matchPreservedDuration(t *testing.T, expected, actual any) bool {
	t.Helper()

	if d, ok := expected.(time.Duration); ok {
		if s, isString := actual.(string); isString {
			assert.Equal(t, d.String(), s)

			return true
		}
	}

	return false
}

// matchPreservedValue accounts for JSON number and duration encoding before comparing payload values.
func matchPreservedValue(t *testing.T, expected, actual any) {
	t.Helper()

	if matchPreservedDuration(t, expected, actual) {
		return
	}

	if num, ok := actual.(json.Number); ok {
		matchJSONNumber(t, expected, num)

		return
	}

	assert.Equal(t, expected, actual)
}
