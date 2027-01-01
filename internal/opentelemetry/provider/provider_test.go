// This is the text that must appear at the top of source files.

package provider

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/opentelemetry/config"
)

const (
	// invalidSampleRate exceeds the upper bound for sampling.
	invalidSampleRate = 1.5
	// testServiceName is a valid service name used in provider tests.
	testServiceName = "test-service"
	// testEndpoint is a valid exporter endpoint used in provider tests.
	testEndpoint = "localhost:4317"
)

func TestInitTracerProvider_NilConfig(t *testing.T) {
	ctx := t.Context()
	shutdown, err := InitTracerProvider(ctx, nil)
	require.NoError(t, err)
	require.NotNil(t, shutdown)

	err = shutdown(ctx)
	assert.NoError(t, err)
}

func TestInitTracerProvider_DisabledConfig(t *testing.T) {
	ctx := t.Context()
	cfg := &config.Config{
		Enabled: false,
	}

	shutdown, err := InitTracerProvider(ctx, cfg)
	require.NoError(t, err)
	require.NotNil(t, shutdown)

	err = shutdown(ctx)
	assert.NoError(t, err)
}

func TestInitTracerProvider_InvalidConfig(t *testing.T) {
	tests := []struct {
		expectedErr error
		cfg         *config.Config
		name        string
	}{
		{
			name: "empty service name",
			cfg: &config.Config{
				ServiceName: "",
				Endpoint:    testEndpoint,
				Protocol:    config.ProtocolGRPC,
				SampleRate:  1.0,
				Enabled:     true,
			},
			expectedErr: config.ErrEmptyServiceName,
		},
		{
			name: "empty endpoint",
			cfg: &config.Config{
				ServiceName: testServiceName,
				Endpoint:    "",
				Protocol:    config.ProtocolGRPC,
				SampleRate:  1.0,
				Enabled:     true,
			},
			expectedErr: config.ErrEmptyEndpoint,
		},
		{
			name: "invalid protocol",
			cfg: &config.Config{
				ServiceName: testServiceName,
				Endpoint:    testEndpoint,
				Protocol:    "tcp",
				SampleRate:  1.0,
				Enabled:     true,
			},
			expectedErr: config.ErrInvalidProtocol,
		},
		{
			name: "invalid sample rate",
			cfg: &config.Config{
				ServiceName: testServiceName,
				Endpoint:    testEndpoint,
				Protocol:    config.ProtocolGRPC,
				SampleRate:  invalidSampleRate,
				Enabled:     true,
			},
			expectedErr: config.ErrInvalidSampleRate,
		},
	}

	for index := range tests {
		tt := &tests[index]
		t.Run(tt.name, func(t *testing.T) {
			shutdown, err := InitTracerProvider(t.Context(), tt.cfg)
			require.Error(t, err)
			assert.Nil(t, shutdown)
			assert.ErrorIs(t, err, tt.expectedErr)
		})
	}
}
