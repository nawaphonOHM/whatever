// Package config provides configuration parsing, validation, and defaults
// for MongoDB connections.
package config

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	intcfg "github.com/nawaphonOHM/whatever/v3/internal/rest/config"
)

type (
	// Config defines configuration options for connecting to MongoDB.
	Config struct {
		BaseFields
		TimeoutFields
		PoolFields
	}
)

const (
	// defaultPort is the standard MongoDB server port.
	defaultPort = 27017
	// defaultConnectTimeoutSec bounds connection establishment by default.
	defaultConnectTimeoutSec = 10
	// defaultServerSelectionTimeout bounds server selection by default, in seconds.
	defaultServerSelectionTimeout = 5
	// defaultSocketTimeoutSec bounds socket operations by default.
	defaultSocketTimeoutSec = 10
	// defaultMaxConnIdleMinutes bounds idle connection lifetime by default.
	defaultMaxConnIdleMinutes = 10
	// defaultMaxPoolSize is the default maximum connection pool size.
	defaultMaxPoolSize = 100
	// defaultMinPoolSize is the default minimum connection pool size.
	defaultMinPoolSize = 5
)

var (
	// ErrNilConfig is returned when operations receive a nil configuration.
	ErrNilConfig = errors.New("mongodb config cannot be nil")

	// errMissingRequiredKeys identifies missing required configuration.
	errMissingRequiredKeys = errors.New("missing required mongodb configuration keys")
	// ErrEmptyHost identifies a missing MongoDB host.
	ErrEmptyHost = errors.New("mongodb host cannot be empty")
	// ErrPasswordMissing identifies a missing password when the username is set.
	ErrPasswordMissing = errors.New("mongodb password cannot be empty when username is provided")
	// ErrUsernameMissing identifies a missing username when the password is set.
	ErrUsernameMissing = errors.New("mongodb username cannot be empty when password is provided")
	// ErrPortOutOfRange identifies a port outside the supported range.
	ErrPortOutOfRange = errors.New("mongodb port must be between 1 and 65535")
	// ErrConnectTimeoutNegative identifies a negative connect timeout.
	ErrConnectTimeoutNegative = errors.New("mongodb connect timeout cannot be negative")
	// ErrServerSelectionTimeoutNegative identifies a negative server-selection timeout.
	ErrServerSelectionTimeoutNegative = errors.New("mongodb server selection timeout cannot be negative")
	// ErrSocketTimeoutNegative identifies a negative socket timeout.
	ErrSocketTimeoutNegative = errors.New("mongodb socket timeout cannot be negative")
	// ErrMaxConnIdleTimeNegative identifies a negative maximum connection idle time.
	ErrMaxConnIdleTimeNegative = errors.New("mongodb max conn idle time cannot be negative")
	// ErrMaxPoolSizeZero identifies a zero maximum connection pool size.
	ErrMaxPoolSizeZero = errors.New("mongodb max pool size must be greater than 0")
	// ErrMinPoolSizeExceedsMax identifies a minimum pool size above the maximum.
	ErrMinPoolSizeExceedsMax = errors.New("mongodb min pool size cannot exceed max pool size")
	// ErrInvalidProtocol identifies a protocol value that MongoDB does not support.
	ErrInvalidProtocol = errors.New("invalid mongodb protocol")
	// ErrInvalidUUIDRepresentation identifies an unsupported UUID representation.
	ErrInvalidUUIDRepresentation = errors.New("invalid mongodb uuid representation")
)

// SetExitFunc overrides the process exit hook used by the central logger worker
// and returns the previous hook.
func SetExitFunc(fn func(int)) func(int) {
	// False positive: borrowing the central worker singleton to configure exit hook is leak-free;
	// proof: TestDefaultWorker_SingletonResourceProof in worker_singleton_proof_test.go.
	prev := central.DefaultWorker().ExitFunc()
	central.DefaultWorker().SetExitFunc(fn)

	return prev
}

// SetDefaults populates the configuration with initial default values.
func (c *Config) SetDefaults() {
	*c = *DefaultConfig()
}

// DefaultConfig returns MongoDB configuration with recommended defaults.
func DefaultConfig() *Config {
	return &Config{
		Port:                   defaultPort,
		Protocol:               ProtocolMongoDB,
		UUIDRepresentation:     UUIDRepresentationUnspecified,
		ConnectTimeout:         defaultConnectTimeoutSec * time.Second,
		ServerSelectionTimeout: defaultServerSelectionTimeout * time.Second,
		SocketTimeout:          defaultSocketTimeoutSec * time.Second,
		MaxConnIdleTime:        defaultMaxConnIdleMinutes * time.Minute,
		MaxPoolSize:            defaultMaxPoolSize,
		MinPoolSize:            defaultMinPoolSize,
	}
}

// LoadConfig loads MongoDB configuration from environment variables with
// OHM9996_MONGODB_* prefix and validates the resulting settings.
// If any required connection or credential settings are missing, it logs
// a diagnostic message and terminates peacefully with exit code 0.
func LoadConfig(filenames ...string) (*Config, error) {
	cfg, err := intcfg.Load[Config](filenames...)
	if err != nil {
		return nil, fmt.Errorf("failed to load mongodb config: %w", err)
	}

	err = verifyLoadedConfig(context.Background(), cfg)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	return cfg, nil
}

// LoadConfigContext loads MongoDB configuration and uses ctx for validation logging.
func LoadConfigContext(ctx context.Context, filenames ...string) (*Config, error) {
	cfg, err := intcfg.Load[Config](filenames...)
	if err != nil {
		return nil, fmt.Errorf("failed to load mongodb config: %w", err)
	}

	err = verifyLoadedConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	return cfg, nil
}

// verifyLoadedConfig ensures required environment keys are present and settings are valid.
func verifyLoadedConfig(ctx context.Context, cfg *Config) error {
	missing := checkMissingRequiredKeys(cfg)
	if len(missing) > 0 {
		msg := fmt.Sprintf("missing required mongodb configuration keys: %v; exiting peacefully", missing)
		central.ExitWithGraceful(context.WithoutCancel(ctx), msg)

		return fmt.Errorf("%w: %v", errMissingRequiredKeys, missing)
	}

	err := cfg.Validate()
	if err != nil {
		return fmt.Errorf("invalid mongodb config: %w", err)
	}

	return nil
}
