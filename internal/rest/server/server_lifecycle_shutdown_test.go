// This is the text that must appear at the top of source files.

package server

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// slowServerTest holds the channels and cancellation needed for a slow shutdown.
	slowServerTest struct {
		cancel  context.CancelFunc
		errCh   <-chan error
		started chan struct{}
		block   chan struct{}
		port    int
	}
)

const (
	// testShutdownTimeout bounds the graceful shutdown in the slow-handler test.
	testShutdownTimeout = 20 * time.Millisecond
)

func TestServer_LifecycleLogging_GracefulShutdownTimeout(t *testing.T) {
	buf, reset := setupLifecycleLogger(t)
	defer reset()

	started, block := make(chan struct{}), make(chan struct{})
	srv, port := createSlowServer(t, started, block)

	cancel, errCh := startWithCancel(srv)
	sst := &slowServerTest{cancel: cancel, errCh: errCh, started: started, block: block, port: port}
	err := runSlowShutdown(t, sst)

	assertShutdownTimeoutLog(t, buf.Bytes(), err)
}

// createSlowServer registers a handler that waits for the block channel to close.
func createSlowServer(t *testing.T, started, block chan struct{}) (*Server, int) {
	t.Helper()

	port := getFreePort(t)
	srv, err := New(&Config{
		Host:            testHost,
		Port:            port,
		Mode:            gin.TestMode,
		ShutdownTimeout: testShutdownTimeout,
	})
	require.NoError(t, err)

	srv.Engine.GET("/slow", func(c *gin.Context) {
		close(started)
		<-block
		c.String(http.StatusOK, "slow")
	})

	return srv, port
}

// triggerSlowRequest blocks in the handler and reports request and body errors.
func triggerSlowRequest(port int, result chan<- error) {
	req, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodGet,
		testURL(testHost, port, "/slow"),
		nil,
	)
	if err != nil {
		result <- err

		return
	}

	client := &http.Client{Timeout: 2 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		result <- err

		return
	}

	defer func() {
		result <- errors.Join(err, resp.Body.Close())
	}()

	_, err = io.Copy(io.Discard, resp.Body)
}

// waitForStarted waits for the slow handler to begin, failing on timeout.
func waitForStarted(t *testing.T, started <-chan struct{}) {
	t.Helper()

	select {
	case <-started:
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for slow request to start")
	}
}

// runSlowShutdown cancels the server while a slow request is active and releases it.
func runSlowShutdown(t *testing.T, sst *slowServerTest) error {
	t.Helper()

	if sst == nil {
		return nil
	}

	released := false
	defer func() {
		if !released {
			close(sst.block)
		}
	}()

	requestErrCh := make(chan error, 1)
	go triggerSlowRequest(sst.port, requestErrCh)

	waitForStarted(t, sst.started)

	sst.cancel()

	err := waitErr(t, sst.errCh)
	close(sst.block)

	released = true

	require.NoError(t, waitErr(t, requestErrCh))

	return err
}

// assertShutdownTimeoutLog checks the shutdown error and its failure log.
func assertShutdownTimeoutLog(t *testing.T, data []byte, err error) {
	t.Helper()
	require.Error(t, err)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Contains(t, err.Error(), "graceful shutdown failed")

	entries := parseJSONLogs(t, data)
	failEntry := findLogEntry(entries, "REST server graceful shutdown failed")
	require.NotNil(t, failEntry)
	assert.Equal(t, "ERROR", failEntry["level"])
	assert.NotEmpty(t, failEntry["error"])
}
