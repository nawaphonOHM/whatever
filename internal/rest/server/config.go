// Package server implements the internal HTTP engine and lifecycle routines.
package server

import (
	"time"

	"github.com/gin-gonic/gin"
	otelcfg "github.com/nawaphonOHM/whatever/v3/internal/opentelemetry/config"
)

const (
	defaultServerPort     = 8080
	decimalBase           = 10
	defaultTimeoutSec     = decimalBase
	defaultIdleTimeoutSec = 60
)

// dur shortens struct field lines for tag length limits.
type dur = time.Duration

// TimeoutFields groups duration settings for the HTTP server.
type TimeoutFields struct {
	ReadTimeout     dur `env:"READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout    dur `env:"WRITE_TIMEOUT" envDefault:"10s"`
	IdleTimeout     dur `env:"IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout dur `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
}

// Config defines the configuration for the HTTP server.
// All environment variable keys use the OHM9996_ prefix.
type Config struct {
	HTTPFields
	ProxyFields
	ResourceFields
	TimeoutFields
	OTel        *otelcfg.Config
	Host        string
	Mode        string
	AppVersion  string
	DisplayName string
	ProfilePath string
	Port            int
	EnableAccessLog bool
	EnableMetrics   bool
	EnableProfiling bool
}

// SetDefaults populates the configuration with initial default values.
func (c *Config) SetDefaults() {
	*c = *DefaultConfig()
}

// DefaultConfig returns server configuration with defaults.
func DefaultConfig() *Config {
	timeout := time.Duration(defaultTimeoutSec) * time.Second
	idle := time.Duration(defaultIdleTimeoutSec) * time.Second
	return &Config{
		Host: "", Port: defaultServerPort, Mode: gin.ReleaseMode, AppVersion: "", DisplayName: "application",
		ProfilePath:     "/debug/pprof",
		EnableAccessLog: true, EnableMetrics: false, EnableProfiling: false,
		ReadTimeout: timeout, WriteTimeout: timeout, IdleTimeout: idle, ShutdownTimeout: timeout,
		HTTPFields:     defaultHTTPFields(),
		ProxyFields:    defaultProxyFields(),
		ResourceFields: defaultResourceFields(),
		OTel:           otelcfg.DefaultConfig(),
	}
}
