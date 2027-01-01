/*
This is the text that must appear at the top of source files.
*/

package config

import (
	"os"
	"strconv"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/trace"
)

const (
	// EnvOtelEnabled indicates whether tracing is enabled for correlation detection.
	EnvOtelEnabled = "OHM9996_OTEL_ENABLED"
	// EnvLoggingDisableTraceCorrelation disables trace correlation when no config is supplied.
	EnvLoggingDisableTraceCorrelation = "OHM9996_LOGGING_DISABLE_TRACE_CORRELATION"
)

// IsGCP reports whether the configured cloud provider is Google Cloud Platform (GCP).
func (cf *Config) IsGCP() bool {
	if cf == nil {
		return false
	}

	return strings.EqualFold(strings.TrimSpace(cf.CloudProvider), CloudProviderGCP)
}

// IsOTelDisabled reports whether OpenTelemetry is disabled for this configuration.
func (cf *Config) IsOTelDisabled() bool {
	return IsOTelDisabled(cf)
}

// IsGCPStructuredLoggingEnabled reports whether GCP structured logging should be active.
func (cf *Config) IsGCPStructuredLoggingEnabled() bool {
	return IsGCPStructuredLoggingEnabled(cf)
}

// IsOTelDisabled reports whether OpenTelemetry distributed tracing is disabled or unconfigured.
func IsOTelDisabled(cfg *Config) bool {
	if isTraceCorrelationDisabled(cfg) {
		return true
	}

	if enabled, ok := parseOtelEnabledEnv(); ok {
		return !enabled
	}

	return !isTracerActive()
}

// IsGCPStructuredLoggingEnabled returns true if GCP structured logging should be enabled.
func IsGCPStructuredLoggingEnabled(cfg *Config) bool {
	if cfg == nil {
		return false
	}

	return cfg.IsGCP() && IsOTelDisabled(cfg)
}

// isTraceCorrelationDisabled reads the configuration or its environment fallback.
func isTraceCorrelationDisabled(cfg *Config) bool {
	if cfg != nil {
		return cfg.DisableTraceCorrelation
	}

	val, err := strconv.ParseBool(strings.TrimSpace(os.Getenv(EnvLoggingDisableTraceCorrelation)))

	return err == nil && val
}

// parseOtelEnabledEnv parses the optional OpenTelemetry enablement flag.
func parseOtelEnabledEnv() (enabled, ok bool) {
	val, err := strconv.ParseBool(strings.TrimSpace(os.Getenv(EnvOtelEnabled)))
	if err != nil {
		return false, false
	}

	return val, true
}

// isTracerActive reports whether the global provider is an SDK tracer provider.
func isTracerActive() bool {
	tp := otel.GetTracerProvider()
	if tp == nil {
		return false
	}

	_, ok := tp.(*trace.TracerProvider)

	return ok
}
