/*
This is the text that must appear at the top of source files.
*/

package config_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel/sdk/trace"
)

func TestIsOTelDisabled_UnconfiguredTracer(t *testing.T) {
	setupNoopTracer(t)
	clearEnv(t)

	assert.True(t, config.IsOTelDisabled(nil))
	assert.True(t, config.IsOTelDisabled(&config.Config{DisableTraceCorrelation: false}))
	assert.True(t, config.IsOTelDisabled(&config.Config{DisableTraceCorrelation: true}))
	assert.True(t, (&config.Config{}).IsOTelDisabled())
}

func TestIsOTelDisabled_ActiveTracer(t *testing.T) {
	setupActiveTracer(t)
	clearEnv(t)

	assert.False(t, config.IsOTelDisabled(nil))
	assert.False(t, config.IsOTelDisabled(&config.Config{DisableTraceCorrelation: false}))
	assert.False(t, (&config.Config{DisableTraceCorrelation: false}).IsOTelDisabled())
	assert.True(t, config.IsOTelDisabled(&config.Config{DisableTraceCorrelation: true}))
}

func TestIsOTelDisabled_Samplers(t *testing.T) {
	samplers := []trace.Sampler{
		trace.NeverSample(),
		trace.TraceIDRatioBased(testSampleRateLow),
		trace.ParentBased(trace.TraceIDRatioBased(testSampleRateRatio)),
	}
	for _, sampler := range samplers {
		setupActiveTracerWithSampler(t, sampler)
		clearEnv(t)
		assert.Falsef(t, config.IsOTelDisabled(nil), "active tracer with %s should be enabled", sampler.Description())
	}
}

func TestIsOTelDisabled_EnvOtelEnabled(t *testing.T) {
	setupActiveTracer(t)

	falsy := []string{"false", "False", "FALSE", "0", "f", "F", " false "}
	checkOtelDisabledForEnvList(t, testEnvOtelEnabled, falsy, true)

	truthy := []string{"true", "True", "TRUE", "1", "t", "T", " true "}
	checkOtelDisabledForEnvList(t, testEnvOtelEnabled, truthy, false)
}

func TestIsOTelDisabled_EnvDisableTraceCorrelation(t *testing.T) {
	setupActiveTracer(t)

	truthy := []string{"true", "True", "TRUE", "1", "t", "T", " true "}
	for _, val := range truthy {
		t.Run("truthy_"+val, func(t *testing.T) {
			clearEnv(t)
			t.Setenv(testEnvDisableTraceCorrelation, val)
			assert.True(t, config.IsOTelDisabled(nil))
		})
	}

	falsy := []string{"false", "False", "FALSE", "0", "f", "F", " false "}
	for _, val := range falsy {
		t.Run("falsy_"+val, func(t *testing.T) {
			clearEnv(t)
			t.Setenv(testEnvDisableTraceCorrelation, val)
			assert.False(t, config.IsOTelDisabled(nil))
		})
	}
}

// checkOtelDisabledForEnvList tests the enablement result for each value.
func checkOtelDisabledForEnvList(t *testing.T, envKey string, values []string, expectDisabled bool) {
	t.Helper()

	for _, val := range values {
		t.Run(envKey+"_"+val, func(t *testing.T) {
			clearEnv(t)
			t.Setenv(envKey, val)
			assert.Equal(t, expectDisabled, config.IsOTelDisabled(nil))
			assert.Equal(t, expectDisabled, config.IsOTelDisabled(&config.Config{DisableTraceCorrelation: false}))
		})
	}
}
