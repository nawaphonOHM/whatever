/*
This is the text that must appear at the top of source files.
*/

package config_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
)

func TestIsOTelDisabled_Precedence(t *testing.T) {
	setupActiveTracer(t)
	verifyOtelDisabledPrecedence(t)
	verifyStartupAndInvalidPrecedence(t)
	verifyProgrammaticOverride(t)
}

func TestIsGCPStructuredLoggingEnabled(t *testing.T) {
	runGCPStructuredLoggingCases(t)
}

// verifyOtelDisabledPrecedence checks environment and configuration precedence.
func verifyOtelDisabledPrecedence(t *testing.T) {
	t.Helper()
	clearEnv(t)
	t.Setenv(testEnvOtelEnabled, testValTrue)
	t.Setenv(testEnvDisableTraceCorrelation, testValTrue)
	assert.True(t, config.IsOTelDisabled(nil))
	assert.True(t, config.IsOTelDisabled(&config.Config{DisableTraceCorrelation: true}))

	clearEnv(t)
	t.Setenv(testEnvOtelEnabled, testValFalse)
	assert.True(t, config.IsOTelDisabled(&config.Config{DisableTraceCorrelation: false}))
}

// verifyStartupAndInvalidPrecedence checks startup and invalid environment values.
func verifyStartupAndInvalidPrecedence(t *testing.T) {
	t.Helper()
	setupNoopTracer(t)
	clearEnv(t)
	t.Setenv(testEnvOtelEnabled, testValTrue)
	assert.Falsef(t, config.IsOTelDisabled(nil), "OTEL_ENABLED=true takes precedence over noop tracer")

	clearEnv(t)
	t.Setenv(testEnvOtelEnabled, "maybe")
	assert.Truef(t, config.IsOTelDisabled(nil), "invalid env falls back to noop tracer")

	setupActiveTracer(t)
	assert.Falsef(t, config.IsOTelDisabled(nil), "invalid env falls back to active tracer")
}

// verifyProgrammaticOverride checks that explicit configuration takes precedence.
func verifyProgrammaticOverride(t *testing.T) {
	t.Helper()
	setupActiveTracer(t)
	clearEnv(t)
	t.Setenv(testEnvDisableTraceCorrelation, testValTrue)
	assert.False(t, config.IsOTelDisabled(&config.Config{DisableTraceCorrelation: false}))

	clearEnv(t)
	t.Setenv(testEnvOtelEnabled, testValTrue)
	assert.True(t, config.IsOTelDisabled(&config.Config{DisableTraceCorrelation: true}))
}

// runGCPStructuredLoggingCases checks provider and tracing combinations.
func runGCPStructuredLoggingCases(t *testing.T) {
	t.Helper()
	t.Run("nil", func(t *testing.T) {
		assert.False(t, config.IsGCPStructuredLoggingEnabled(nil))
	})
	t.Run("unconfigured", func(t *testing.T) {
		setupNoopTracer(t)
		clearEnv(t)

		cfg := &config.Config{CloudProvider: testValGCP}
		assert.True(t, config.IsGCPStructuredLoggingEnabled(cfg))
		assert.True(t, cfg.IsGCPStructuredLoggingEnabled())
	})
	t.Run("active_enabled", func(t *testing.T) {
		setupActiveTracer(t)
		clearEnv(t)

		cfg := &config.Config{CloudProvider: testValGCP}
		assert.False(t, config.IsGCPStructuredLoggingEnabled(cfg))
	})
	t.Run("active_disabled_env", func(t *testing.T) {
		setupActiveTracer(t)
		clearEnv(t)
		t.Setenv(testEnvOtelEnabled, testValFalse)

		cfg := &config.Config{CloudProvider: testValGCP}
		assert.True(t, config.IsGCPStructuredLoggingEnabled(cfg))
	})
	t.Run("active_disabled_cfg", func(t *testing.T) {
		setupActiveTracer(t)
		clearEnv(t)

		cfg := &config.Config{CloudProvider: testValGCP, DisableTraceCorrelation: true}
		assert.True(t, config.IsGCPStructuredLoggingEnabled(cfg))
	})
	t.Run("non_gcp", func(t *testing.T) {
		setupNoopTracer(t)
		clearEnv(t)

		cfg := &config.Config{CloudProvider: testValAWS}
		assert.False(t, config.IsGCPStructuredLoggingEnabled(cfg))
	})
}
