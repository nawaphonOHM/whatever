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

const testShutdownTimeout = 20 * time.Millisecond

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

func triggerSlowRequest(ctx context.Context, port int) error {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		serverTestURL(port, "/slow"),
		nil,
	)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	_, readErr := io.Copy(io.Discard, resp.Body)
	closeErr := resp.Body.Close()
	return errors.Join(readErr, closeErr)
}

func waitForStarted(t *testing.T, started <-chan struct{}) {
	t.Helper()

	select {
	case <-started:
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for slow request to start")
	}
}

type slowServerTest struct {
	cancel  context.CancelFunc
	errCh   <-chan error
	started chan struct{}
	block   chan struct{}
	port    int
}

func runSlowShutdown(t *testing.T, sst *slowServerTest) error {
	t.Helper()
	if sst == nil {
		return nil
	}
	requestDone := make(chan error, 1)
	go func() {
		requestDone <- triggerSlowRequest(t.Context(), sst.port)
	}()
	waitForStarted(t, sst.started)

	sst.cancel()
	err := waitErr(t, sst.errCh)
	close(sst.block)
	require.NoError(t, <-requestDone)
	return err
}

func assertShutdownTimeoutLog(t *testing.T, data []byte, err error) {
	t.Helper()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "graceful shutdown failed")

	entries := parseJSONLogs(t, data)
	failEntry := findLogEntry(entries, "REST server graceful shutdown failed")
	require.NotNil(t, failEntry)
	assert.Equal(t, "ERROR", failEntry["level"])
	assert.NotEmpty(t, failEntry["error"])
}

func TestServer_LifecycleLogging_GracefulShutdownTimeout(t *testing.T) {
	buf, reset := setupLifecycleLogger(t)
	defer reset()

	started, block := make(chan struct{}), make(chan struct{})
	srv, port := createSlowServer(t, started, block)

	cancel, errCh := startWithCancel(t, srv)
	sst := &slowServerTest{cancel: cancel, errCh: errCh, started: started, block: block, port: port}
	err := runSlowShutdown(t, sst)

	assertShutdownTimeoutLog(t, buf.Bytes(), err)
}
