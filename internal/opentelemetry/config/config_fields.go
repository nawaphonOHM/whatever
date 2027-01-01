// This is the text that must appear at the top of source files.

package config

import (
	"errors"
	"strings"
)

type (
	// Config defines the configuration options for OpenTelemetry distributed tracing.
	// All environment variable keys use the OHM9996_OTEL_ prefix.
	Config struct {
		ServiceName string   `env:"OHM9996_OTEL_SERVICE_NAME" envDefault:"whatever-service"`
		Endpoint    string   `env:"OHM9996_OTEL_EXPORTER_OTLP_ENDPOINT" envDefault:"localhost:4317"`
		Protocol    string   `env:"OHM9996_OTEL_EXPORTER_OTLP_PROTOCOL" envDefault:"grpc"`
		SkipPaths   []string `env:"OHM9996_OTEL_SKIP_PATHS" envSeparator:","`
		SampleRate  float64  `env:"OHM9996_OTEL_SAMPLE_RATE" envDefault:"1.0"`
		Enabled     bool     `env:"OHM9996_OTEL_ENABLED" envDefault:"true"`
		Insecure    bool     `env:"OHM9996_OTEL_INSECURE" envDefault:"true"`
	}
)

const (
	// ProtocolGRPC selects OTLP over gRPC.
	ProtocolGRPC = "grpc"
	// ProtocolHTTP selects OTLP over HTTP using the default protobuf encoding.
	ProtocolHTTP = "http"
	// ProtocolHTTPProtobuf selects OTLP over HTTP with protobuf encoding.
	ProtocolHTTPProtobuf = "http/protobuf"
	// ProtocolHTTPJSON selects OTLP over HTTP with JSON encoding.
	ProtocolHTTPJSON = "http/json"

	// MinPort is the lowest accepted endpoint port.
	MinPort = 1
	// MaxPort is the highest accepted endpoint port.
	MaxPort = 65535
	// MinSampleRate is the lowest accepted trace sampling rate.
	MinSampleRate = 0.0
	// MaxSampleRate is the highest accepted trace sampling rate.
	MaxSampleRate = 1.0
)

// Sentinel errors for OpenTelemetry configuration validation.
var (
	// ErrNilConfig is returned when validating a nil configuration.
	ErrNilConfig = errors.New("opentelemetry config cannot be nil")

	// ErrEmptyServiceName is returned when the service name is empty while telemetry is enabled.
	ErrEmptyServiceName = errors.New("service name cannot be empty")

	// ErrEmptyEndpoint is returned when the endpoint is empty while telemetry is enabled.
	ErrEmptyEndpoint = errors.New("endpoint cannot be empty")

	// ErrInvalidProtocol is returned when the exporter protocol is unsupported.
	ErrInvalidProtocol = errors.New("invalid protocol: must be grpc, http, http/protobuf, or http/json")

	// ErrInvalidSampleRate is returned when the sample rate is outside [0.0, 1.0] or NaN/Inf.
	ErrInvalidSampleRate = errors.New("sample rate must be between 0.0 and 1.0")

	// ErrInvalidEndpoint is returned when the endpoint URL or host:port is malformed.
	ErrInvalidEndpoint = errors.New("invalid endpoint")
)

// IsGRPC returns true if the configured protocol is gRPC.
func (c *Config) IsGRPC() bool {
	if c == nil {
		return false
	}

	return strings.EqualFold(strings.TrimSpace(c.Protocol), ProtocolGRPC)
}

// isHTTPProtocol returns true if protocol string matches any supported HTTP variant.
func isHTTPProtocol(p string) bool {
	return p == ProtocolHTTP || p == ProtocolHTTPProtobuf || p == ProtocolHTTPJSON
}

// IsHTTP returns true if the configured protocol is any HTTP-based protocol.
func (c *Config) IsHTTP() bool {
	if c == nil {
		return false
	}

	return isHTTPProtocol(strings.ToLower(strings.TrimSpace(c.Protocol)))
}

// isNonEmptyMatch returns true if skip is non-empty and equals path.
func isNonEmptyMatch(skip, path string) bool {
	if skip == "" {
		return false
	}

	return skip == path
}

// matchPath searches skipPaths for a match against path.
func matchPath(skipPaths []string, path string) bool {
	for _, skip := range skipPaths {
		if isNonEmptyMatch(skip, path) {
			return true
		}
	}

	return false
}

// ShouldSkip returns true if the given request path matches any path in SkipPaths.
func (c *Config) ShouldSkip(path string) bool {
	if c == nil {
		return false
	}

	return matchPath(c.SkipPaths, path)
}
