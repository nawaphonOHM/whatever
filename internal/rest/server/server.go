// This is the text that must appear at the top of source files.

package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
)

type (
	// Server encapsulates the Gin engine and HTTP server lifecycle.
	Server struct {
		Engine     *gin.Engine
		Config     *Config
		httpServer *http.Server
	}
)

// New creates and initializes a new Server instance.
func New(cfg *Config) (*Server, error) {
	return newWithContext(context.Background(), cfg)
}

// newWithContext creates a server and attaches ctx to initialization logs.
func newWithContext(ctx context.Context, cfg *Config) (*Server, error) {
	decorated := callstack.DecorateContextFunc("server.New", func(ctx context.Context) (*Server, error) {
		logging.InfoContext(ctx, "entering REST server initialization state")

		serverConfig := resolveConfigContext(ctx, cfg)
		applyServerDefaults(serverConfig)
		logging.InfoContext(ctx, "REST server configuration choices",
			"host", serverConfig.Host,
			"port", serverConfig.Port,
			"mode", serverConfig.Mode,
			"shutdown_timeout", serverConfig.ShutdownTimeout.String(),
			"access_log", serverConfig.EnableAccessLog,
			"metrics", serverConfig.EnableMetrics,
			"profiling", serverConfig.EnableProfiling,
		)

		engine := gin.New()

		optionsErr := applyServerOptions(engine, serverConfig)
		if optionsErr != nil {
			return nil, optionsErr
		}

		logging.InfoContext(
			ctx,
			"REST server initialization complete",
			"addr",
			fmt.Sprintf("%s:%d", serverConfig.Host, serverConfig.Port),
		)

		return &Server{
			Engine:     engine,
			Config:     serverConfig,
			httpServer: buildHTTPServer(serverConfig, engine),
		}, nil
	})

	return decorated(ctx)
}

// resolveConfig returns cfg or defaults when cfg is nil.
func resolveConfig(cfg *Config) *Config {
	if cfg != nil {
		return cfg
	}

	logging.Info("nil REST server configuration provided; falling back to default configuration")

	return DefaultConfig()
}

// resolveConfigContext returns cfg or defaults and logs with ctx when cfg is nil.
func resolveConfigContext(ctx context.Context, cfg *Config) *Config {
	if cfg != nil {
		return cfg
	}

	logging.InfoContext(ctx, "nil REST server configuration provided; falling back to default configuration")

	return DefaultConfig()
}

// ensureShutdownTimeout sets a positive shutdown timeout.
func ensureShutdownTimeout(c *Config) {
	if c.ShutdownTimeout > 0 {
		return
	}

	c.ShutdownTimeout = defaultTimeoutSec * time.Second
}

// applyGinMode sets gin mode when configured.
func applyGinMode(c *Config) {
	if c.Mode == "" {
		return
	}

	gin.SetMode(c.Mode)
}

// applyServerDefaults normalizes config before server construction.
func applyServerDefaults(c *Config) {
	applyGinMode(c)
	ensureShutdownTimeout(c)
}

// buildHTTPServer constructs the net/http server for cfg and engine.
func buildHTTPServer(c *Config, engine *gin.Engine) *http.Server {
	return &http.Server{
		Addr:              fmt.Sprintf("%s:%d", c.Host, c.Port),
		Handler:           engine,
		ReadTimeout:       c.ReadTimeout,
		ReadHeaderTimeout: c.ReadHeaderTimeout,
		WriteTimeout:      c.WriteTimeout,
		IdleTimeout:       c.IdleTimeout,
		MaxHeaderBytes:    c.MaxHeaderBytes,
	}
}
