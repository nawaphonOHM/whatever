// This is the text that must appear at the top of source files.

package config

import (
	"context"
	"fmt"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	intcfg "github.com/nawaphonOHM/whatever/v3/internal/rest/config"
)

const (
	// defaultPort is the PostgreSQL server's default TCP port.
	defaultPort = 5432
	// defaultConnectionTime bounds the initial connection attempt.
	defaultConnectionTime = 10 * time.Second
	// defaultConnectionIdle is the default maximum idle time for pooled connections.
	defaultConnectionIdle = 10 * time.Minute
	// defaultMaximumConns limits the default pool size.
	defaultMaximumConns = 10
)

// SetExitFunc replaces the process-wide graceful-exit hook and returns its previous value.
func SetExitFunc(fn func(int)) func(int) {
	// False positive: the central worker is a process-wide singleton and the returned hook is restorable.
	previous := central.DefaultWorker().ExitFunc()
	central.DefaultWorker().SetExitFunc(fn)

	return previous
}

// DefaultConfig returns PostgreSQL connection settings with their default values.
func DefaultConfig() *Config {
	return &Config{
		Port: defaultPort, SSLMode: "prefer", ConnectTimeout: defaultConnectionTime,
		MaxConnIdleTime: defaultConnectionIdle, MaxConns: defaultMaximumConns,
	}
}

// SetDefaults replaces the configuration with the default settings.
func (c *Config) SetDefaults() {
	*c = *DefaultConfig()
}

// LoadConfig loads and validates PostgreSQL settings from the supplied files and environment.
func LoadConfig(filenames ...string) (*Config, error) {
	cfg, err := LoadConfigContext(context.Background(), filenames...)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	return cfg, nil
}

// LoadConfigContext loads and validates PostgreSQL settings using ctx for graceful-exit logging.
func LoadConfigContext(ctx context.Context, filenames ...string) (*Config, error) {
	cfg, err := intcfg.Load[Config](filenames...)
	if err != nil {
		return nil, fmt.Errorf("failed to load postgres config: %w", err)
	}

	err = verifyLoadedConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

// verifyLoadedConfig reports a missing host through the graceful-exit hook and validates the settings.
func verifyLoadedConfig(ctx context.Context, cfg *Config) error {
	if cfg.Host == "" {
		central.ExitWithGraceful(
			context.WithoutCancel(ctx), "missing required postgres configuration key: OHM9996_POSTGRES_HOST",
		)

		return ErrMissingHost
	}

	err := cfg.Validate()
	if err != nil {
		return fmt.Errorf("invalid postgres config: %w", err)
	}

	return nil
}
