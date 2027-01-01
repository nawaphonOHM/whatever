// This is the text that must appear at the top of source files.

package server

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const (
	// overrideSampleRate is the configured OpenTelemetry sampling rate.
	overrideSampleRate = 0.5
	// overrideTimeout15s is the configured read and write timeout.
	overrideTimeout15s = 15 * time.Second
	// overrideIdleTimeout90s is the configured idle timeout.
	overrideIdleTimeout90s = 90 * time.Second
	// overrideShutdownTimeout20s is the configured shutdown timeout.
	overrideShutdownTimeout20s = 20 * time.Second
	// overrideHeaderTimeout8s is the configured header read timeout.
	overrideHeaderTimeout8s = 8 * time.Second
)

func TestConfig_EnvironmentOverrides(t *testing.T) {
	clearServerConfigEnv(t)
	setServerConfigOverrides(t)

	cfg := loadServerConfig(t)
	assertOverrideBase(t, cfg)
	assertOverrideProxy(t, cfg)
	assertOverrideHTTP(t, cfg)
	assertOverrideResource(t, cfg)
	assertOverrideTelemetry(t, cfg)
}

// assertOverrideBase checks the overridden server identity and timeout settings.
func assertOverrideBase(t *testing.T, cfg *Config) {
	t.Helper()

	assert.Equal(t, "127.0.0.1", cfg.Host)
	assert.Equal(t, overridePort, cfg.Port)
	assert.Equal(t, "test", cfg.Mode)
	assert.Equal(t, "2.0.0", cfg.AppVersion)
	assert.Equal(t, "custom-app", cfg.DisplayName)
	assert.Equal(t, overrideTimeout15s, cfg.ReadTimeout)
	assert.Equal(t, overrideTimeout15s, cfg.WriteTimeout)
	assert.Equal(t, overrideIdleTimeout90s, cfg.IdleTimeout)
	assert.Equal(t, overrideShutdownTimeout20s, cfg.ShutdownTimeout)
}

// assertOverrideProxy checks the overridden proxy and client IP settings.
func assertOverrideProxy(t *testing.T, cfg *Config) {
	t.Helper()

	assert.Equal(t, []string{"10.0.0.0/8", "192.168.1.1"}, cfg.TrustedProxies)
	assert.Equal(t, []string{"X-Custom-IP", "X-Real-IP"}, cfg.RemoteIPHeaders)
	assert.False(t, cfg.ForwardedByClientIP)
}

// assertOverrideHTTP checks the overridden routing and CORS settings.
func assertOverrideHTTP(t *testing.T, cfg *Config) {
	t.Helper()

	assert.False(t, cfg.RedirectTrailingSlash)
	assert.True(t, cfg.RedirectFixedPath)
	assert.False(t, cfg.HandleMethodNotAllowed)
	assert.True(t, cfg.UseRawPath)
	assert.False(t, cfg.UnescapePathValues)
	assert.True(t, cfg.RemoveExtraSlash)
	assert.Equal(t, "/custom/cors.yaml", cfg.CORSPath)
}

// assertOverrideResource checks the overridden body and header limits.
func assertOverrideResource(t *testing.T, cfg *Config) {
	t.Helper()

	assert.Equal(t, int64(overrideBodySize), cfg.MaxBodySize)
	assert.Equal(t, overrideHeaderTimeout8s, cfg.ReadHeaderTimeout)
	assert.Equal(t, overrideHeaders, cfg.MaxHeaderBytes)
}

// assertOverrideOTel checks the overridden OpenTelemetry exporter settings.
func assertOverrideOTel(t *testing.T, cfg *Config) {
	t.Helper()

	assert.NotNil(t, cfg.OTel)
	assert.False(t, cfg.OTel.Enabled)
	assert.Equal(t, "custom-otel-service", cfg.OTel.ServiceName)
	assert.Equal(t, "collector:4318", cfg.OTel.Endpoint)
	assert.Equal(t, "http", cfg.OTel.Protocol)
	assert.False(t, cfg.OTel.Insecure)
	assert.Equal(t, overrideSampleRate, cfg.OTel.SampleRate)
	assert.Equal(t, []string{"/custom-skip"}, cfg.OTel.SkipPaths)
}

// assertOverrideTelemetry checks overridden logging, profiling and telemetry settings.
func assertOverrideTelemetry(t *testing.T, cfg *Config) {
	t.Helper()

	assert.Equal(t, "/custom/pprof", cfg.ProfilePath)
	assert.False(t, cfg.EnableAccessLog)
	assert.True(t, cfg.EnableMetrics)
	assert.True(t, cfg.EnableProfiling)
	assertOverrideOTel(t, cfg)
}
