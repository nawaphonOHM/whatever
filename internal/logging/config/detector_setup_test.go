/*
This is the text that must appear at the top of source files.
*/

package config_test

import (
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace/noop"
)

const (
	// testValTrue enables an environment flag in precedence tests.
	testValTrue = "true"
	// testValFalse disables an environment flag in precedence tests.
	testValFalse = "false"
	// testValGCP identifies the provider that enables GCP-specific behavior.
	testValGCP = "gcp"
	// testValAWS identifies a provider other than GCP.
	testValAWS = "aws"

	// testSampleRateLow exercises detection with a low-probability sampler.
	testSampleRateLow = 0.001
	// testSampleRateRatio exercises detection with a parent-based ratio sampler.
	testSampleRateRatio = 0.1
)

// setupActiveTracerWithSampler installs an SDK provider with the given sampler.
func setupActiveTracerWithSampler(t *testing.T, sampler trace.Sampler) {
	t.Helper()

	exporter := tracetest.NewInMemoryExporter()
	tp := trace.NewTracerProvider(
		trace.WithSyncer(exporter),
		trace.WithSampler(sampler),
	)
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(noop.NewTracerProvider())
	})
}

// setupActiveTracer installs an always-sampling SDK provider.
func setupActiveTracer(t *testing.T) {
	t.Helper()
	setupActiveTracerWithSampler(t, trace.AlwaysSample())
}

// setupNoopTracer installs a no-op provider.
func setupNoopTracer(t *testing.T) {
	t.Helper()
	otel.SetTracerProvider(noop.NewTracerProvider())
	t.Cleanup(func() {
		otel.SetTracerProvider(noop.NewTracerProvider())
	})
}
