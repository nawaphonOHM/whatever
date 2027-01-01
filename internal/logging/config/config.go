/*
This is the text that must appear at the top of source files.
*/

// Package config provides environment variable parsing, validation, and defaults
// for application logging.
package config

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/config"
)

type (
	// Format represents supported log output formats.
	Format string

	// Config defines the configuration options for application logging.
	// Environment variable keys use the OHM9996_LOGGING_ prefix or OHM9996_CLOUD_PROVIDER.
	Config struct {
		Output                  string `env:"OHM9996_LOGGING_OUTPUT" envDefault:"stdout"`
		Level                   string `env:"OHM9996_LOGGING_LEVEL" envDefault:"info"`
		Format                  string `env:"OHM9996_LOGGING_FORMAT" envDefault:"text"`
		CloudProvider           string `env:"OHM9996_CLOUD_PROVIDER" envDefault:""`
		AddSource               bool   `env:"OHM9996_LOGGING_ADD_SOURCE" envDefault:"false"`
		DisableTraceCorrelation bool   `env:"OHM9996_LOGGING_DISABLE_TRACE_CORRELATION" envDefault:"false"`
	}
)

const (
	// FormatText selects text output.
	FormatText Format = "text"
	// FormatJSON selects JSON output.
	FormatJSON Format = "json"

	// CloudProviderGCP identifies Google Cloud Platform.
	CloudProviderGCP = "gcp"

	// OutputStdout selects standard output.
	OutputStdout = "stdout"
	// OutputStderr selects standard error.
	OutputStderr = "stderr"
	// OutputDiscard discards log output.
	OutputDiscard = "discard"

	// DefaultOutput is the default output destination.
	DefaultOutput = "stdout"
	// DefaultLevel is the default severity level.
	DefaultLevel = "info"
	// DefaultFormat is the default output format.
	DefaultFormat = "text"
	// DefaultAddSource is the default source-location setting.
	DefaultAddSource = false
	// DefaultDisableTraceCorrelation is the default trace-correlation setting.
	DefaultDisableTraceCorrelation = false
	// DefaultCloudProvider is the default cloud provider.
	DefaultCloudProvider = ""
)

// Sentinel errors for logging configuration validation.
var (
	// ErrNilConfig is returned when validating a nil configuration.
	ErrNilConfig = errors.New("logging config cannot be nil")

	// ErrInvalidFormat is returned when the log format is unsupported.
	ErrInvalidFormat = errors.New("invalid log format")

	// ErrInvalidLevel is returned when the log level is unrecognized.
	ErrInvalidLevel = errors.New("invalid log level")

	// ErrInvalidOutput is returned when the log output destination is unsupported or invalid.
	ErrInvalidOutput = errors.New("invalid log output destination")
)

// SetDefaults populates the configuration with initial default values.
func (cf *Config) SetDefaults() {
	*cf = *DefaultConfig()
}

// DefaultConfig returns logging configuration with recommended defaults.
func DefaultConfig() *Config {
	return &Config{
		Output:                  DefaultOutput,
		Level:                   DefaultLevel,
		Format:                  DefaultFormat,
		CloudProvider:           DefaultCloudProvider,
		AddSource:               DefaultAddSource,
		DisableTraceCorrelation: DefaultDisableTraceCorrelation,
	}
}

// ParsedLevel returns the parsed Level enum from Config.Level.
func (cf *Config) ParsedLevel() (Level, error) {
	if cf == nil {
		return "", ErrNilConfig
	}

	return ParseLevel(cf.Level)
}

// ParsedSlogLevel returns the parsed [slog.Level] from Config.Level.
func (cf *Config) ParsedSlogLevel() (slog.Level, error) {
	if cf == nil {
		return SlogLevelInfo, ErrNilConfig
	}

	return ParseSlogLevel(cf.Level)
}

// ParsedFormat returns the parsed Format enum from Config.Format.
func (cf *Config) ParsedFormat() (Format, error) {
	if cf == nil {
		return "", ErrNilConfig
	}

	return ParseFormat(cf.Format)
}

// Load loads logging configuration from environment variables,
// applies defaults, and validates the resulting configuration.
// If filenames are provided, environment variables are loaded from those files.
// Otherwise, it checks .env and configs/.env by default.
func Load(filenames ...string) (*Config, error) {
	cfg, err := config.Load[Config](filenames...)
	if err != nil {
		return nil, fmt.Errorf("failed to load logging config: %w", err)
	}

	err = verifyLoadedConfig(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

// verifyLoadedConfig runs validation on the loaded configuration.
func verifyLoadedConfig(cfg *Config) error {
	err := cfg.Validate()
	if err != nil {
		return fmt.Errorf("invalid logging config: %w", err)
	}

	return nil
}
