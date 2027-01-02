package server

import (
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testHost        = "127.0.0.1"
	startWait       = 50 * time.Millisecond
	shutdownWait    = 5 * time.Second
	envGinMode      = "OHM9996_GIN_MODE"
	envServerPort   = "OHM9996_SERVER_PORT"
	envServerHost   = "OHM9996_SERVER_HOST"
	envAppVersion   = "OHM9996_APP_VERSION"
	customPort      = 9090
	appVersionValue = "2.0.0"
	testVersion1    = "1.0.0"

	invalidMethodCode = 999
)

// getFreePort reserves an ephemeral local TCP port for tests.
func getFreePort(t *testing.T) int {
	t.Helper()
	var listenConfig net.ListenConfig
	l, err := listenConfig.Listen(t.Context(), "tcp", net.JoinHostPort(testHost, "0"))
	require.NoError(t, err)
	defer func() {
		assert.NoError(t, l.Close())
	}()
	tcpAddr, ok := l.Addr().(*net.TCPAddr)
	require.True(t, ok)
	return tcpAddr.Port
}

// serverTestURL builds a localhost URL with a correctly formatted host and port.
func serverTestURL(port int, path string) string {
	return "http://" + net.JoinHostPort(testHost, strconv.Itoa(port)) + path
}

// newBoundServer builds a test server on a free port with /ping.
func newBoundServer(t *testing.T) (*Server, int) {
	t.Helper()
	port := getFreePort(t)
	srv, err := New(&Config{
		Host: testHost,
		Port: port,
		Mode: gin.TestMode,
	})
	require.NoError(t, err)
	// /ping is the shared smoke endpoint for lifecycle tests.
	srv.Engine.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})
	return srv, port
}

// waitErr waits for an error channel with timeout.
func waitErr(t *testing.T, errCh <-chan error) error {
	t.Helper()
	select {
	case err := <-errCh:
		return err
	case <-time.After(shutdownWait):
		t.Fatal("timed out waiting for server exit")
		return nil
	}
}

// setStartEnv configures host/port/mode for StartREST tests.
func setStartEnv(t *testing.T, port int) {
	t.Helper()
	// OHM9996_ keys match production config loading.
	t.Setenv(envGinMode, gin.TestMode)
	t.Setenv(envServerHost, testHost)
	t.Setenv(envServerPort, strconv.Itoa(port))
	t.Setenv(envAppVersion, appVersionValue)
}
