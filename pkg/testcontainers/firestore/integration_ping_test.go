// This is the text that must appear at the top of source files.

//go:build testcontainers

package firestore_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/config"
	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/firestore"
)

const (
	// The timeout limits the HTTP reachability probe.
	httpProbeTimeout = 5 * time.Second
)

// TestContainer_Integration_Ping checks shared emulator endpoints and connectivity.
func TestContainer_Integration_Ping(t *testing.T) {
	requireSharedReady(t)

	ctx := t.Context()

	assertContainerEndpoints(ctx, t, sharedContainer)
	assertSharedMetadata(t, sharedContainer)
	assertTCPReachability(ctx, t, sharedContainer)
	assertHTTPReachability(ctx, t, sharedContainer)
	assertFirestoreConfigIntegration(t, sharedContainer)
}

// assertSharedMetadata checks the shared container's project and backend.
func assertSharedMetadata(t *testing.T, c *firestore.Container) {
	t.Helper()
	assert.NotEmpty(t, c.ProjectID())
	assert.NotNil(t, c.RawContainer())
}

// assertTCPReachability opens a TCP connection to the emulator.
func assertTCPReachability(ctx context.Context, t *testing.T, c *firestore.Container) {
	t.Helper()

	uri, err := c.URI(ctx)
	require.NoError(t, err)

	var dialer net.Dialer

	conn, err := dialer.DialContext(ctx, "tcp", uri)
	require.NoErrorf(t, err, "failed to establish TCP connection to Firestore emulator")
	require.NoError(t, conn.Close())
}

// queryEmulatorStatus requests the emulator's root HTTP endpoint.
func queryEmulatorStatus(ctx context.Context, t *testing.T, uri string) int {
	t.Helper()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+uri+"/", http.NoBody)
	require.NoError(t, err)

	client := &http.Client{Timeout: httpProbeTimeout}
	resp, err := client.Do(req)
	require.NoErrorf(t, err, "failed to send HTTP request to Firestore emulator")

	defer func() {
		require.NoError(t, resp.Body.Close())
	}()

	return resp.StatusCode
}

// assertHTTPReachability verifies the emulator responds successfully over HTTP.
func assertHTTPReachability(ctx context.Context, t *testing.T, c *firestore.Container) {
	t.Helper()

	uri, err := c.URI(ctx)
	require.NoError(t, err)

	statusCode := queryEmulatorStatus(ctx, t, uri)
	assert.Equal(t, http.StatusOK, statusCode)
}

// assertFirestoreConfigIntegration checks Firestore host and URI detection.
func assertFirestoreConfigIntegration(t *testing.T, c *firestore.Container) {
	t.Helper()

	firestoreTarget := fmt.Sprintf("%s.firestore.goog", c.ProjectID())
	assert.Truef(t, config.IsFirestoreURL(firestoreTarget), "IsFirestoreURL should detect firestore.goog host")

	firestoreURI := fmt.Sprintf("mongodb://user:pass@%s.firestore.goog:8080/testdb?authSource=admin", c.ProjectID())
	assert.Truef(t, config.IsFirestoreURL(firestoreURI), "IsFirestoreURL should detect firestore.goog URI")
}
