// This is the text that must appear at the top of source files.

package server

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// customReadHeaderSec is the header read timeout in the custom wiring fixture.
	customReadHeaderSec = 8
	// customMaxHeader is the header byte limit in the custom wiring fixture.
	customMaxHeader = 2097152
	// customMaxBody is the body size limit in the custom wiring fixture.
	customMaxBody = 67108864
)

func TestNew_WithCustomWiring(t *testing.T) {
	cfg := customWiringConfig()
	srv, err := New(cfg)
	require.NoError(t, err)
	require.NotNil(t, srv)
	assert.Equal(t, fmt.Sprintf("%s:%d", testHost, customPort), srv.httpServer.Addr)
	assertCustomEngineWiring(t, srv.Engine)
	assertCustomServerWiring(t, srv.httpServer)
}

// customWiringConfig builds a configuration with nondefault engine and resource settings.
func customWiringConfig() *Config {
	cfg := DefaultConfig()

	cfg.Host = testHost
	cfg.Port = customPort
	cfg.Mode = gin.TestMode
	applyCustomResourceConfig(cfg)
	applyCustomEngineConfig(cfg)

	return cfg
}

// applyCustomResourceConfig sets the resource limits used by the wiring test.
func applyCustomResourceConfig(cfg *Config) {
	cfg.ReadHeaderTimeout = customReadHeaderSec * time.Second
	cfg.MaxHeaderBytes = customMaxHeader
	cfg.MaxBodySize = customMaxBody
}

// applyCustomEngineConfig sets the proxy and routing options used by the wiring test.
func applyCustomEngineConfig(cfg *Config) {
	cfg.ForwardedByClientIP = false
	cfg.RemoteIPHeaders = []string{"X-Custom-IP"}
	cfg.TrustedProxies = []string{"192.168.1.0/24"}
	cfg.RedirectTrailingSlash = false
	cfg.RedirectFixedPath = true
	cfg.HandleMethodNotAllowed = false
	cfg.UseRawPath = true
	cfg.UnescapePathValues = false
	cfg.RemoveExtraSlash = true
}

// assertCustomEngineWiring checks that custom settings reached the Gin engine.
func assertCustomEngineWiring(t *testing.T, engine *gin.Engine) {
	t.Helper()

	assert.False(t, engine.RedirectTrailingSlash)
	assert.True(t, engine.RedirectFixedPath)
	assert.False(t, engine.HandleMethodNotAllowed)
	assert.True(t, engine.UseRawPath)
	assert.False(t, engine.UnescapePathValues)
	assert.True(t, engine.RemoveExtraSlash)
	assert.False(t, engine.ForwardedByClientIP)
	assert.Equal(t, []string{"X-Custom-IP"}, engine.RemoteIPHeaders)
	assert.Equal(t, int64(customMaxBody), engine.MaxMultipartMemory)
}

// assertCustomServerWiring checks that header settings reached the HTTP server.
func assertCustomServerWiring(t *testing.T, hs *http.Server) {
	t.Helper()

	assert.Equal(t, customReadHeaderSec*time.Second, hs.ReadHeaderTimeout)
	assert.Equal(t, customMaxHeader, hs.MaxHeaderBytes)
}
