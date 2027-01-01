// This is the text that must appear at the top of source files.

package rest

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// envAPIGroup names the legacy API group environment setting exercised by tests.
	envAPIGroup = "OHM9996_SERVER_API_GROUP"
	// testGroupRaw is the raw API group environment value.
	testGroupRaw = "raw"
	// testGroupStd is the standard API group environment value.
	testGroupStd = "standard"
	// testCustomPath is the route used in API group tests.
	testCustomPath = "/custom"
)

// assertResponseStatus executes a GET request and asserts the HTTP status code.
func assertResponseStatus(t *testing.T, url string, expectedStatus int) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	require.NoError(t, err)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, resp.Body.Close()) }()
	defer drainBody(t, resp.Body)

	assert.Equal(t, expectedStatus, resp.StatusCode)
}

// assertStatusNotFound asserts GET request returns 404 Not Found.
func assertStatusNotFound(t *testing.T, url string) {
	t.Helper()
	assertResponseStatus(t, url, http.StatusNotFound)
}

// httpGetBody performs a GET request and returns status and body string.
func httpGetBody(t *testing.T, url string) (int, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	require.NoError(t, err)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer func() {
		defer http.DefaultClient.CloseIdleConnections()

		require.NoError(t, resp.Body.Close())
	}()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp.StatusCode, string(body)
}

// httpPostBody performs a POST request and returns status and body string.
func httpPostBody(t *testing.T, url, payload string) (int, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, bytes.NewBufferString(payload))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer func() {
		defer http.DefaultClient.CloseIdleConnections()

		require.NoError(t, resp.Body.Close())
	}()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp.StatusCode, string(body)
}

// cleanupTimeoutServer stops a regression server and then fails the test.
func cleanupTimeoutServer(t *testing.T, errCh <-chan error) {
	t.Helper()

	select {
	case err := <-errCh:
		t.Logf("regression server exited: %v", err)
	case <-time.After(shutdownWait):
		t.Log("timed out waiting for regression server cleanup")
	}

	t.Fatal("StartREST did not fail fast within timeout; server may have started")
}

// startRESTWithTimeout runs StartREST bounded by a short failure timeout.
func startRESTWithTimeout(t *testing.T, bp *BluePrint) error {
	t.Helper()
	setStartEnv(t, getFreePort(t))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	errCh := make(chan error, 1)

	go func() { errCh <- startREST(ctx, bp) }()

	select {
	case err := <-errCh:
		return err
	case <-time.After(1 * time.Second):
		cancel()
		cleanupTimeoutServer(t, errCh)

		return nil
	}
}
