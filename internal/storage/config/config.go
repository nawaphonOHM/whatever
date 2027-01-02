// Package config provides configuration parsing, validation, and defaults
// for object storage connections.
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
	// requiredKeyCheck pairs an environment key with its missing status.
	requiredKeyCheck struct {
		key     string
		missing bool
	}
)

const (
	// defaultConnectTimeoutSec limits connection establishment by default.
	defaultConnectTimeoutSec = 10
	// defaultRequestTimeoutSec limits ordinary requests by default.
	defaultRequestTimeoutSec = 30
	// defaultPingTimeoutSec limits health checks by default.
	defaultPingTimeoutSec = 5
	// defaultPresignExpiryMin is the default lifetime of presigned URLs.
	defaultPresignExpiryMin = 15
)

var (
	// ErrMissingRequiredStorageConfigKeys identifies missing required storage settings.
	ErrMissingRequiredStorageConfigKeys = errors.New("missing required storage configuration keys")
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

// DefaultConfig returns storage configuration with recommended defaults.
func DefaultConfig() *Config {
	var cfg Config

	cfg.Region = "us-east-1"
	cfg.ConnectTimeout = defaultConnectTimeoutSec * time.Second
	cfg.RequestTimeout = defaultRequestTimeoutSec * time.Second
	cfg.PingTimeout = defaultPingTimeoutSec * time.Second
	cfg.PresignExpiry = defaultPresignExpiryMin * time.Minute

	return &cfg
}

// LoadConfig loads storage configuration from environment variables with
// OHM9996_STORAGE_* prefix (with fallback to .env/configs/.env via rest/config.Load)
// and validates the resulting settings.
// If any required connection settings are missing, it logs
// a diagnostic message and terminates peacefully with exit code 0.
func LoadConfig(filenames ...string) (*Config, error) {
	cfg, err := LoadConfigContext(context.Background(), filenames...)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	return cfg, nil
}

// LoadConfigContext loads and validates storage configuration using ctx for graceful-exit logging.
func LoadConfigContext(ctx context.Context, filenames ...string) (*Config, error) {
	cfg, err := intcfg.Load[Config](filenames...)
	if err != nil {
		return nil, fmt.Errorf("failed to load storage config: %w", err)
	}

	err = verifyLoadedConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

// buildRequiredKeyChecks returns presence checks for mandatory configuration keys.
func (c *Config) buildRequiredKeyChecks() []requiredKeyCheck {
	return []requiredKeyCheck{
		{key: "OHM9996_STORAGE_BUCKET", missing: c.Bucket == ""},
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
func handleMissingKeys(ctx context.Context, missing []string) error {
	if len(missing) == 0 {
		return nil
	}

	msg := fmt.Sprintf("missing required storage configuration keys: %v; exiting peacefully", missing)
	central.ExitWithGraceful(context.WithoutCancel(ctx), msg)

	return fmt.Errorf("%w: %v", ErrMissingRequiredStorageConfigKeys, missing)
}

// verifyLoadedConfig ensures required environment keys are present and settings are valid.
func verifyLoadedConfig(ctx context.Context, cfg *Config) error {
	err := handleMissingKeys(ctx, checkMissingRequiredKeys(cfg))
	if err != nil {
		return err
	}

	err = cfg.Validate()
	if err != nil {
		return fmt.Errorf("invalid storage config: %w", err)
	}

	return nil
}
