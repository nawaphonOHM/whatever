// This is the text that must appear at the top of source files.

package server

import (
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

const (
	// testDefaultTimeout is the expected default read, write and shutdown timeout.
	testDefaultTimeout = 10 * time.Second
	// testDefaultIdleTimeout is the expected default idle timeout.
	testDefaultIdleTimeout = 60 * time.Second
	// testDefaultHeaderTimeout is the expected default header read timeout.
	testDefaultHeaderTimeout = 5 * time.Second
)

func TestConfig_DefaultValues(t *testing.T) {
	clearServerConfigEnv(t)

	cfg := loadServerConfig(t)
	assertBaseDefaults(t, cfg)
	assertProxyDefaults(t, cfg)
	assertHTTPDefaults(t, cfg)
	assertResourceDefaults(t, cfg)
	assertTelemetryDefaults(t, cfg)
}

// assertBaseDefaults checks the default server identity and timeout settings.
func assertBaseDefaults(t *testing.T, cfg *Config) {
	t.Helper()

	assert.Empty(t, cfg.Host)
	assert.Equal(t, defaultServerPort, cfg.Port)
	assert.Equal(t, gin.ReleaseMode, cfg.Mode)
	assert.Empty(t, cfg.AppVersion)
	assert.Equal(t, "application", cfg.DisplayName)
	assert.Equal(t, testDefaultTimeout, cfg.ReadTimeout)
	assert.Equal(t, testDefaultTimeout, cfg.WriteTimeout)
	assert.Equal(t, testDefaultIdleTimeout, cfg.IdleTimeout)
	assert.Equal(t, testDefaultTimeout, cfg.ShutdownTimeout)
}

// assertProxyDefaults checks the default trusted proxy and client IP settings.
func assertProxyDefaults(t *testing.T, cfg *Config) {
	t.Helper()

	assert.Nil(t, cfg.TrustedProxies)
	assert.Equal(t, []string{"X-Forwarded-For", "X-Real-IP"}, cfg.RemoteIPHeaders)
	assert.True(t, cfg.ForwardedByClientIP)
}

// assertHTTPDefaults checks default routing and CORS settings.
func assertHTTPDefaults(t *testing.T, cfg *Config) {
	t.Helper()

	assert.True(t, cfg.RedirectTrailingSlash)
	assert.False(t, cfg.RedirectFixedPath)
	assert.True(t, cfg.HandleMethodNotAllowed)
	assert.False(t, cfg.UseRawPath)
	assert.True(t, cfg.UnescapePathValues)
	assert.False(t, cfg.RemoveExtraSlash)
	assert.Empty(t, cfg.CORSPath)
}

// assertResourceDefaults checks default body and header limits.
func assertResourceDefaults(t *testing.T, cfg *Config) {
	t.Helper()

	assert.Equal(t, int64(defaultMaxBodySize), cfg.MaxBodySize)
	assert.Equal(t, testDefaultHeaderTimeout, cfg.ReadHeaderTimeout)
	assert.Equal(t, defaultMaxHeaderBytes, cfg.MaxHeaderBytes)
}

// assertOTelDefaults checks the default OpenTelemetry exporter settings.
func assertOTelDefaults(t *testing.T, cfg *Config) {
	t.Helper()

	assert.NotNil(t, cfg.OTel)
	assert.True(t, cfg.OTel.Enabled)
	assert.Equal(t, "whatever-service", cfg.OTel.ServiceName)
	assert.Equal(t, "localhost:4317", cfg.OTel.Endpoint)
	assert.Equal(t, "grpc", cfg.OTel.Protocol)
	assert.True(t, cfg.OTel.Insecure)
	assert.Equal(t, 1.0, cfg.OTel.SampleRate)
	assert.Nil(t, cfg.OTel.SkipPaths)
}

// assertTelemetryDefaults checks default logging, profiling and telemetry settings.
func assertTelemetryDefaults(t *testing.T, cfg *Config) {
	t.Helper()

	assert.Equal(t, "/debug/pprof", cfg.ProfilePath)
	assert.True(t, cfg.EnableAccessLog)
	assert.False(t, cfg.EnableMetrics)
	assert.False(t, cfg.EnableProfiling)
	assertOTelDefaults(t, cfg)
}
