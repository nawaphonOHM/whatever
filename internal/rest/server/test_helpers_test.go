// This is the text that must appear at the top of source files.

package server

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// testHost binds lifecycle test servers to IPv4 loopback.
	testHost = "127.0.0.1"
	// startWait is the delay used after starting a test server.
	startWait = 50 * time.Millisecond
	// shutdownWait bounds the wait for lifecycle test servers to exit.
	shutdownWait = 5 * time.Second
	// envGinMode names the Gin mode setting used by startup tests.
	envGinMode = "OHM9996_GIN_MODE"
	// envServerPort names the port setting used by startup tests.
	envServerPort = "OHM9996_SERVER_PORT"
	// envServerHost names the host setting used by startup tests.
	envServerHost = "OHM9996_SERVER_HOST"
	// envAppVersion names the application version setting used by startup tests.
	envAppVersion = "OHM9996_APP_VERSION"
	// customPort is the explicit port used by configuration tests.
	customPort = 9090
	// appVersionValue is the application version used by startup tests.
	appVersionValue = "2.0.0"
	// testVersion1 is an application version fixture.
	testVersion1 = "1.0.0"

	// invalidMethodCode is an unsupported HTTP method fixture.
	invalidMethodCode = 999
)

func TestTestURLHostPort(t *testing.T) {
	for _, tc := range []struct {
		host string
		want string
	}{
		{host: "127.0.0.1", want: "http://127.0.0.1:8080/ping"},
		{host: "::1", want: "http://[::1]:8080/ping"},
	} {
		t.Run(tc.host, func(t *testing.T) {
			assert.Equal(t, tc.want, testURL(tc.host, 8080, "/ping"))
		})
	}
}

// testURL constructs a test URL with an IPv6-safe host and port.
func testURL(host string, port int, path string) string {
	return "http://" + net.JoinHostPort(host, strconv.Itoa(port)) + path
}

// newBackgroundTestRequest creates an in-process request with a background context.
func newBackgroundTestRequest(method, target string, body io.Reader) *http.Request {
	return httptest.NewRequestWithContext(context.Background(), method, target, body)
}

// getTestURL performs a GET request and fails the test on request or transport errors.
func getTestURL(t *testing.T, url string) *http.Response {
	t.Helper()

	return getTestURLContext(t.Context(), t, url)
}

// getTestURLContext performs a GET request with the supplied context.
func getTestURLContext(ctx context.Context, t *testing.T, url string) *http.Response {
	t.Helper()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	require.NoError(t, err)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	return resp
}

// getFreePort reserves an ephemeral local TCP port for tests.
func getFreePort(t *testing.T) int {
	t.Helper()

	l, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", net.JoinHostPort(testHost, "0"))
	require.NoError(t, err)

	defer func() {
		assert.NoError(t, l.Close())
	}()

	tcpAddr, ok := l.Addr().(*net.TCPAddr)
	require.True(t, ok)

	return tcpAddr.Port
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
	t.Setenv(envServerPort, fmt.Sprintf("%d", port))
	t.Setenv(envAppVersion, appVersionValue)
}
