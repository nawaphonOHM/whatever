// This is the text that must appear at the top of source files.

package rest

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const (
	// testValue is a sample string value for REST tests.
	testValue = "value"
	// invalidMethod is an unsupported HTTPMethod value.
	invalidMethod = 999
	// testStatus is a successful HTTP status used in tests.
	testStatus = 200
	// testUnknownStatus is a nonstandard HTTP status used in tests.
	testUnknownStatus = 999
)

// newTestContext creates a Gin context with a GET request and response recorder.
func newTestContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", http.NoBody)

	return c, w
}

// occupyTCPPort keeps a local ephemeral TCP port bound until the caller closes it.
func occupyTCPPort(t *testing.T) (net.Listener, int) {
	t.Helper()

	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", net.JoinHostPort(testHost, "0"))
	require.NoError(t, err)

	tcpAddr, ok := l.Addr().(*net.TCPAddr)
	require.True(t, ok)

	return l, tcpAddr.Port
}
