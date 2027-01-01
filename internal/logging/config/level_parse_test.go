/*
This is the text that must appear at the top of source files.
*/

package config_test

import (
	"log/slog"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSlogLevel_Valid(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected slog.Level
	}{
		{"trace", "trace", config.SlogLevelTrace},
		{"TRACE", testTrace, config.SlogLevelTrace},
		{"debug", "debug", config.SlogLevelDebug},
		{"DEBUG", testDebug, config.SlogLevelDebug},
		{"info", "info", config.SlogLevelInfo},
		{"INFO", testInfo, config.SlogLevelInfo},
		{"empty", "", config.SlogLevelInfo},
		{"warn", "warn", config.SlogLevelWarn},
		{"warning", "warning", config.SlogLevelWarn},
		{"error", "error", config.SlogLevelError},
		{"fatal", "fatal", config.SlogLevelFatal},
		{"critical", "critical", config.SlogLevelFatal},
		{"crit", "crit", config.SlogLevelFatal},
		{"panic", "panic", config.SlogLevelFatal},
	}

	for i := range tests {
		tt := tests[i]
		t.Run(tt.name, func(t *testing.T) {
			slvl, err := config.ParseSlogLevel(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, slvl)
		})
	}
}

func TestParseSlogLevel_Invalid(t *testing.T) {
	invalidInputs := []string{
		"unknown",
		"none",
		"all",
	}

	for _, in := range invalidInputs {
		t.Run(in, func(t *testing.T) {
			slvl, err := config.ParseSlogLevel(in)
			require.Error(t, err)
			assert.ErrorIs(t, err, config.ErrInvalidLevel)
			assert.Equal(t, slog.Level(0), slvl)
		})
	}
}

func TestLevel_SlogLevel(t *testing.T) {
	tests := []struct {
		lvl      config.Level
		expected slog.Level
	}{
		{config.LevelTrace, config.SlogLevelTrace},
		{config.LevelDebug, config.SlogLevelDebug},
		{config.LevelInfo, config.SlogLevelInfo},
		{config.LevelWarn, config.SlogLevelWarn},
		{config.LevelError, config.SlogLevelError},
		{config.LevelFatal, config.SlogLevelFatal},
	}

	for _, tt := range tests {
		t.Run(string(tt.lvl), func(t *testing.T) {
			slvl, err := tt.lvl.SlogLevel()
			require.NoError(t, err)
			assert.Equal(t, tt.expected, slvl)
		})
	}

	t.Run("invalid level SlogLevel", func(t *testing.T) {
		invalid := config.Level("INVALID")
		_, err := invalid.SlogLevel()
		require.ErrorIs(t, err, config.ErrInvalidLevel)
	})
}
