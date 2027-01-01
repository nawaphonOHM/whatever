// This is the text that must appear at the top of source files.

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

	// requiredKeyCheck associates an environment key with its presence check.
	requiredKeyCheck struct {
		key     string
		missing bool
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

	err = verifyLoadedConfig(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

// buildRequiredKeyChecks returns presence checks for mandatory configuration keys.
func (c *Config) buildRequiredKeyChecks() []requiredKeyCheck {
	return []requiredKeyCheck{
		{key: "OHM9996_MONGODB_HOST", missing: c.Host == ""},
	}
}

// checkMissingRequiredKeys checks whether any required environment keys are unset.
func checkMissingRequiredKeys(cfg *Config) []string {
	var missing []string

	for _, check := range cfg.buildRequiredKeyChecks() {
		if check.missing {
			missing = append(missing, check.key)
		}
	}

	return missing
}

// handleMissingKeys inspects missing keys and initiates peaceful termination via Central Log if any are missing.
func handleMissingKeys(missing []string) error {
	if len(missing) == 0 {
		return nil
	}

	msg := fmt.Sprintf("missing required mongodb configuration keys: %v; exiting peacefully", missing)
	central.ExitWithGraceful(context.Background(), msg)

	return fmt.Errorf("missing required mongodb configuration keys: %v", missing)
}

// verifyLoadedConfig ensures required environment keys are present and settings are valid.
func verifyLoadedConfig(cfg *Config) error {
	err := handleMissingKeys(checkMissingRequiredKeys(cfg))
	if err != nil {
		return err
	}

	err = cfg.Validate()
	if err != nil {
		return fmt.Errorf("invalid mongodb config: %w", err)
	}

	return nil
}
