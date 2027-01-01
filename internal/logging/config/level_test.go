/*
This is the text that must appear at the top of source files.
*/

package config_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseLevel_Valid(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected config.Level
	}{
		{"trace lower", "trace", config.LevelTrace},
		{"trace upper", testTrace, config.LevelTrace},
		{"trace spaces", "  trace  ", config.LevelTrace},
		{"debug lower", "debug", config.LevelDebug},
		{"debug upper", testDebug, config.LevelDebug},
		{"info lower", "info", config.LevelInfo},
		{"info upper", testInfo, config.LevelInfo},
		{"info empty", "", config.LevelInfo},
		{"info whitespace", "   ", config.LevelInfo},
		{"warn lower", "warn", config.LevelWarn},
		{"warn upper", testWarn, config.LevelWarn},
		{"warning lower", "warning", config.LevelWarn},
		{"warning upper", "WARNING", config.LevelWarn},
		{"error lower", "error", config.LevelError},
		{"error upper", testError, config.LevelError},
		{"fatal lower", "fatal", config.LevelFatal},
		{"fatal upper", testFatal, config.LevelFatal},
		{"critical lower", "critical", config.LevelFatal},
		{"critical upper", "CRITICAL", config.LevelFatal},
		{"crit lower", "crit", config.LevelFatal},
		{"crit upper", "CRIT", config.LevelFatal},
		{"panic lower", "panic", config.LevelFatal},
		{"panic upper", "PANIC", config.LevelFatal},
	}

	for i := range tests {
		tt := tests[i]
		t.Run(tt.name, func(t *testing.T) {
			lvl, err := config.ParseLevel(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, lvl)
		})
	}
}

func TestParseLevel_Invalid(t *testing.T) {
	invalidInputs := []string{
		"unknown",
		"verbose",
		"err",
		"inf",
		"123",
	}

	for _, in := range invalidInputs {
		t.Run(in, func(t *testing.T) {
			lvl, err := config.ParseLevel(in)
			require.Error(t, err)
			assert.ErrorIs(t, err, config.ErrInvalidLevel)
			assert.Empty(t, lvl)
		})
	}
}

func TestLevel_String(t *testing.T) {
	assert.Equal(t, testTrace, config.LevelTrace.String())
	assert.Equal(t, testDebug, config.LevelDebug.String())
	assert.Equal(t, testInfo, config.LevelInfo.String())
	assert.Equal(t, testWarn, config.LevelWarn.String())
	assert.Equal(t, testError, config.LevelError.String())
	assert.Equal(t, testFatal, config.LevelFatal.String())
}
