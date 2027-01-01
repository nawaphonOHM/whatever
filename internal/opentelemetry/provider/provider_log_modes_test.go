// This is the text that must appear at the top of source files.

package provider

import (
	"bytes"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/internal/opentelemetry/config"
)

type (
	// providerLogMode selects a logger capture and the field containing its level.
	providerLogMode struct {
		capture  func(*bytes.Buffer) func()
		levelKey string
	}
)

// jsonProviderLogMode captures provider logs in the standard JSON format.
func jsonProviderLogMode() providerLogMode {
	return providerLogMode{
		capture:  func(output *bytes.Buffer) func() { return core.CaptureLogs(output) },
		levelKey: fieldLevel,
	}
}

// gcpProviderLogMode captures provider logs in the GCP JSON format.
func gcpProviderLogMode() providerLogMode {
	return providerLogMode{capture: captureGCPProviderLogs, levelKey: fieldSeverity}
}

// captureGCPProviderLogs redirects GCP logs to output until reset.
func captureGCPProviderLogs(output *bytes.Buffer) func() {
	handler := core.NewGCPHandler(output, nil)
	return core.SetTestLogger(core.NewWithHandler(handler))
}

// captureProviderLogEntries initializes and shuts down a provider while collecting logs.
func captureProviderLogEntries(
	t *testing.T,
	cfg *config.Config,
	mode providerLogMode,
) ([]map[string]any, error) {
	t.Helper()

	output := new(bytes.Buffer)
	reset := mode.capture(output)

	defer reset()

	shutdown, err := InitTracerProvider(t.Context(), cfg)
	if err != nil {
		return parseLogEntries(t, output.Bytes()), err
	}

	err = shutdown(t.Context())
	if err != nil {
		return parseLogEntries(t, output.Bytes()), err
	}

	return parseLogEntries(t, output.Bytes()), nil
}

// activeProviderTestConfig supplies a valid provider configuration for log tests.
func activeProviderTestConfig() *config.Config {
	return &config.Config{
		ServiceName: "test-service",
		Endpoint:    "127.0.0.1:4317",
		Protocol:    config.ProtocolGRPC,
		SampleRate:  testSampleRateHalf,
		Enabled:     true,
		Insecure:    true,
	}
}
