// This is the text that must appear at the top of source files.

package server

import (
	"context"
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	intcfg "github.com/nawaphonOHM/whatever/v3/internal/rest/config"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
)

// LoadConfig loads server configuration with structured logging.
func LoadConfig(filenames ...string) (*Config, error) {
	return loadConfigContext(context.Background(), filenames...)
}

// loadConfigContext loads server configuration with context-aware structured logging.
func loadConfigContext(ctx context.Context, filenames ...string) (*Config, error) {
	decorated := callstack.DecorateContextFunc("server.LoadConfig", func(ctx context.Context) (*Config, error) {
		logging.InfoContext(ctx, "loading REST configuration")
		logConfigFallback(ctx, filenames)

		cfg, err := intcfg.Load[Config](filenames...)
		if err != nil {
			logging.ErrorContext(ctx, "failed to load REST server config", "error", err)

			return nil, fmt.Errorf("failed to load server config: %w", err)
		}

		logging.InfoContext(ctx, "REST configuration loaded successfully")

		return cfg, nil
	})

	return decorated(ctx)
}

// logConfigFallback reports the default environment files when none are specified.
func logConfigFallback(ctx context.Context, filenames []string) {
	if len(filenames) == 0 {
		logging.InfoContext(
			ctx,
			"falling back to default env configuration files",
			"files",
			intcfg.DefaultEnvFiles(),
		)
	}
}
