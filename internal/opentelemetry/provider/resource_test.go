// This is the text that must appear at the top of source files.

package provider

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

const (
	// sampleRateNegative tests sampling below the lower bound.
	sampleRateNegative = -0.5
	// sampleRateExcessive tests sampling above the upper bound.
	sampleRateExcessive = 1.5
	// sampleRateHalf exercises the ratio-based sampler.
	sampleRateHalf = 0.5
)

var (
	// errGenericResource is an unrelated error used to exercise fatal resource failures.
	errGenericResource = errors.New("generic error")
)

func TestNewResource_Attributes(t *testing.T) {
	ctx := t.Context()
	serviceName := "test-resource-service"

	res, err := newResource(ctx, serviceName)
	require.NoError(t, err)
	require.NotNil(t, res)

	assertServiceAttributes(t, res, serviceName)
	assertTelemetryAttributes(t, res)
}

func TestIsFatalResourceError(t *testing.T) {
	assert.False(t, isFatalResourceError(nil))
	assert.False(t, isFatalResourceError(resource.ErrPartialResource))
	assert.True(t, isFatalResourceError(errGenericResource))
}

func TestBuildSampler(t *testing.T) {
	tests := []struct {
		name        string
		containsStr string
		rate        float64
	}{
		{
			name:        "zero rate never samples",
			containsStr: "AlwaysOffSampler",
			rate:        0.0,
		},
		{
			name:        "negative rate never samples",
			containsStr: "AlwaysOffSampler",
			rate:        sampleRateNegative,
		},
		{
			name:        "one rate always samples",
			containsStr: "AlwaysOnSampler",
			rate:        1.0,
		},
		{
			name:        "greater than one rate always samples",
			containsStr: "AlwaysOnSampler",
			rate:        sampleRateExcessive,
		},
		{
			name:        "ratio sampler description",
			containsStr: "TraceIDRatioBased",
			rate:        sampleRateHalf,
		},
	}

	for index := range tests {
		tt := &tests[index]
		t.Run(tt.name, func(t *testing.T) {
			sampler := buildSampler(tt.rate)
			assert.NotNil(t, sampler)

			desc := sampler.Description()
			assert.Contains(t, desc, tt.containsStr)
			assert.Contains(t, desc, "ParentBased")
		})
	}
}

// assertServiceAttributes checks the service name and fallback version resource attributes.
func assertServiceAttributes(t *testing.T, res *resource.Resource, serviceName string) {
	t.Helper()

	attrs := res.Set()
	serviceNameVal, exists := attrs.Value(semconv.ServiceNameKey)
	require.True(t, exists)
	assert.Equal(t, serviceName, serviceNameVal.AsString())

	serviceVersionVal, exists := attrs.Value(semconv.ServiceVersionKey)
	require.True(t, exists)
	assert.Equal(t, DefaultServiceVersion, serviceVersionVal.AsString())
}

// assertTelemetryAttributes checks the SDK name and language resource attributes.
func assertTelemetryAttributes(t *testing.T, res *resource.Resource) {
	t.Helper()

	attrs := res.Set()
	telemetrySDKVal, exists := attrs.Value(semconv.TelemetrySDKNameKey)
	require.True(t, exists)
	assert.Equal(t, "opentelemetry", telemetrySDKVal.AsString())

	telemetryLangVal, exists := attrs.Value(semconv.TelemetrySDKLanguageKey)
	require.True(t, exists)
	assert.Equal(t, "go", telemetryLangVal.AsString())
}
