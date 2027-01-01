// This is the text that must appear at the top of source files.

package provider

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	loggingconfig "github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/internal/opentelemetry/config"
)

const (
	// testSampleRateHalf is the sampling rate recorded in active lifecycle logs.
	testSampleRateHalf = 0.5
)

func TestInitTracerProvider_LogsDisabledLifecycle(t *testing.T) {
	logs := captureProviderLogs(t, func() {
		shutdown, err := InitTracerProvider(t.Context(), &config.Config{Enabled: false})
		require.NoError(t, err)
		require.NoError(t, shutdown(t.Context()))
	})

	for _, message := range []string{
		"entering OpenTelemetry provider initialization state",
		"OpenTelemetry disabled; falling back to noop tracer provider",
		"OpenTelemetry provider initialization complete",
	} {
		require.Contains(t, logs, message)
	}
}

func TestInitTracerProvider_LogsActiveChoices(t *testing.T) {
	logs := captureProviderLogs(t, func() {
		shutdown, err := InitTracerProvider(t.Context(), &config.Config{
			ServiceName: "lifecycle-service",
			Endpoint:    "127.0.0.1:4317",
			Protocol:    config.ProtocolGRPC,
			SampleRate:  testSampleRateHalf,
			Enabled:     true,
			Insecure:    true,
		})
		require.NoError(t, err)
		require.NoError(t, shutdown(t.Context()))
	})

	for _, message := range []string{
		"OpenTelemetry provider configuration choices",
		"OpenTelemetry exporter choice",
		"OpenTelemetry sampling rate selected",
		"OpenTelemetry provider initialization complete",
	} {
		require.Contains(t, logs, message)
	}

	require.Contains(t, logs, "protocol=grpc")
	require.Contains(t, logs, "sample_rate=0.5")
}

// captureProviderLogs records lifecycle logs and restores the previous logger on cleanup.
func captureProviderLogs(t *testing.T, fn func()) string {
	t.Helper()

	previous := core.Default()

	var output bytes.Buffer

	testLogger := core.NewText(&output, loggingconfig.LevelInfo)
	core.SetDefault(testLogger)
	t.Cleanup(func() {
		core.SetDefault(previous)
		require.NoError(t, testLogger.Close())
	})

	fn()
	testLogger.Flush()

	return output.String()
}
