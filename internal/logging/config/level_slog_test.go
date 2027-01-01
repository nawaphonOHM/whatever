/*
This is the text that must appear at the top of source files.
*/

package config_test

import (
	"log/slog"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
)

const (
	// testSlogBelowTrace exercises levels below the trace boundary.
	testSlogBelowTrace slog.Level = -10
	// testSlogBetweenTraceDebug exercises the interval above trace and below debug.
	testSlogBetweenTraceDebug slog.Level = -6
	// testSlogBetweenDebugInfo exercises the interval above debug and below info.
	testSlogBetweenDebugInfo slog.Level = -2
	// testSlogBetweenInfoWarn exercises the interval above info and below warn.
	testSlogBetweenInfoWarn slog.Level = 2
	// testSlogLevelBetweenWarnError exercises the interval above warn and below error.
	testSlogLevelBetweenWarnError slog.Level = 6
	// testSlogLevelBetweenErrorFatal exercises the interval above error and below fatal.
	testSlogLevelBetweenErrorFatal slog.Level = 10
	// testSlogLevelAboveFatal exercises levels above the fatal boundary.
	testSlogLevelAboveFatal slog.Level = 14
)

func TestLevelFromSlog(t *testing.T) {
	tests := []struct {
		name     string
		expected config.Level
		input    slog.Level
	}{
		{"below trace", config.LevelTrace, testSlogBelowTrace},
		{"trace level", config.LevelTrace, config.SlogLevelTrace},
		{"between trace and debug", config.LevelDebug, testSlogBetweenTraceDebug},
		{"debug level", config.LevelDebug, config.SlogLevelDebug},
		{"between debug and info", config.LevelDebug, testSlogBetweenDebugInfo},
		{"info level", config.LevelInfo, config.SlogLevelInfo},
		{"between info and warn", config.LevelInfo, testSlogBetweenInfoWarn},
		{"warn level", config.LevelWarn, config.SlogLevelWarn},
		{"between warn and error", config.LevelWarn, testSlogLevelBetweenWarnError},
		{"error level", config.LevelError, config.SlogLevelError},
		{"between error and fatal", config.LevelError, testSlogLevelBetweenErrorFatal},
		{"fatal level", config.LevelFatal, config.SlogLevelFatal},
		{"above fatal", config.LevelFatal, testSlogLevelAboveFatal},
	}

	for i := range tests {
		tt := tests[i]
		t.Run(tt.name, func(t *testing.T) {
			lvl := config.LevelFromSlog(tt.input)
			assert.Equal(t, tt.expected, lvl)
		})
	}
}
