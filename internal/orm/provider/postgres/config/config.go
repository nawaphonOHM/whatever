package config

import (
	"context"
	"fmt"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	intcfg "github.com/nawaphonOHM/whatever/v3/internal/rest/config"
)

const (
	defaultPort           = 5432
	defaultConnectionTime = 10 * time.Second
	defaultConnectionIdle = 10 * time.Minute
	defaultMaximumConns   = 10
)

func SetExitFunc(fn func(int)) func(int) {
	// False positive: the central worker is a process-wide singleton and the returned hook is restorable.
	previous := central.DefaultWorker().ExitFunc()
	central.DefaultWorker().SetExitFunc(fn)
	return previous
}

func DefaultConfig() *Config {
	return &Config{
		Port: defaultPort, SSLMode: "prefer", ConnectTimeout: defaultConnectionTime,
		MaxConnIdleTime: defaultConnectionIdle, MaxConns: defaultMaximumConns,
	}
}

func (c *Config) SetDefaults() {
	*c = *DefaultConfig()
}

func LoadConfig(filenames ...string) (*Config, error) {
	cfg, err := intcfg.Load[Config](filenames...)
	if err != nil {
		return nil, fmt.Errorf("failed to load postgres config: %w", err)
	}
	if err := verifyLoadedConfig(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func verifyLoadedConfig(cfg *Config) error {
	if cfg.Host == "" {
		central.ExitWithGraceful(
			context.Background(), "missing required postgres configuration key: OHM9996_POSTGRES_HOST",
		)
		return ErrMissingHost
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid postgres config: %w", err)
	}
	return nil
}
