// This is the text that must appear at the top of source files.

package rest

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test helpers for E2E tests.

const (
	// testHost is the loopback address used by test servers.
	testHost = "127.0.0.1"
	// startWait is the interval between listener readiness checks.
	startWait = 50 * time.Millisecond
	// shutdownWait bounds server startup polling and shutdown waits.
	shutdownWait = 5 * time.Second
	// envGinMode selects the Gin runtime mode.
	envGinMode = "OHM9996_GIN_MODE"
	// envServerPort selects the server's listening port.
	envServerPort = "OHM9996_SERVER_PORT"
	// envServerHost selects the server's listening host.
	envServerHost = "OHM9996_SERVER_HOST"
	// envAppVersion selects the application version in server logs.
	envAppVersion = "OHM9996_APP_VERSION"
)

// testBaseURL returns the local address used by the end-to-end tests.
func testBaseURL(port int) string {
	return "http://" + net.JoinHostPort(testHost, strconv.Itoa(port))
}

// getFreePort reserves an ephemeral local TCP port for tests.
func getFreePort(t *testing.T) int {
	t.Helper()

	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", net.JoinHostPort(testHost, "0"))
	require.NoError(t, err)

	defer func() {
		assert.NoError(t, l.Close())
	}()

	tcpAddr, ok := l.Addr().(*net.TCPAddr)
	require.True(t, ok)

	return tcpAddr.Port
}

// setStartEnv configures host/port/mode for StartREST tests.
func setStartEnv(t *testing.T, port int) {
	t.Helper()
	t.Setenv(envGinMode, gin.TestMode)
	t.Setenv(envServerHost, testHost)
	t.Setenv(envServerPort, fmt.Sprintf("%d", port))
	t.Setenv(envAppVersion, "1.0.0")
	t.Setenv("OHM9996_SERVER_CORS_PATH", "")
}

// restServerRun controls an asynchronous REST server used by tests.
type restServerRun struct {
	errCh  <-chan error
	cancel context.CancelFunc
}

// startRESTAsync launches StartREST and waits for bind.
func startRESTAsync(
	t *testing.T,
	bluePrint *BluePrint,
) *restServerRun {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	errCh := make(chan error, 1)
	go func() { errCh <- startREST(ctx, bluePrint) }()

	waitForRESTListener(errCh)

	return &restServerRun{errCh: errCh, cancel: cancel}
}

// waitForRESTListener polls until the server listens, exits, or reaches the timeout.
func waitForRESTListener(errCh <-chan error) {
	address := net.JoinHostPort(os.Getenv(envServerHost), os.Getenv(envServerPort))
	deadline := time.Now().Add(shutdownWait)
	for time.Now().Before(deadline) {
		if waitForRESTListenerAttempt(address, errCh) {
			return
		}
	}
}

// waitForRESTListenerAttempt checks one listener attempt and waits before retrying.
func waitForRESTListenerAttempt(address string, errCh <-chan error) bool {
	if len(errCh) > 0 || isRESTListenerAvailable(address) {
		return true
	}

	time.Sleep(startWait)

	return false
}

// isRESTListenerAvailable reports whether a TCP connection can be opened and closed.
func isRESTListenerAvailable(address string) bool {
	connection, err := (&net.Dialer{Timeout: startWait}).DialContext(context.Background(), "tcp", address)
	if err != nil {
		return false
	}

	return connection.Close() == nil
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

// cancelAndWait cancels REST serving and waits for StartREST exit.
func cancelAndWait(t *testing.T, run *restServerRun) {
	t.Helper()
	run.cancel()
	assert.NoError(t, waitErr(t, run.errCh))
}

// assertStatusOK performs GET and asserts status OK.
func assertStatusOK(t *testing.T, url string) {
	t.Helper()
	assertResponseStatus(t, url, http.StatusOK)
}
