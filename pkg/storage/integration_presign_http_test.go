//go:build testcontainers

// This is the text that must appear at the top of source files.

package storage_test

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

const (
	// presignedHTTPTimeout bounds HTTP round trips against the fixture.
	presignedHTTPTimeout = 15 * time.Second
)

// sendLocalStackPresignedRequest performs the signed request and reads its response.
func sendLocalStackPresignedRequest(t *testing.T, signed *storage.PresignedURL, payload []byte) (int, []byte) {
	t.Helper()

	request := newLocalStackPresignedRequest(t, signed, payload)
	response, err := (&http.Client{Timeout: presignedHTTPTimeout}).Do(request)
	require.NoError(t, err)

	defer func() { require.NoError(t, response.Body.Close()) }()

	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)

	return response.StatusCode, body
}

// newLocalStackPresignedRequest applies the signed method, URL, and headers to a request.
func newLocalStackPresignedRequest(t *testing.T, signed *storage.PresignedURL, payload []byte) *http.Request {
	t.Helper()

	request, err := http.NewRequestWithContext(t.Context(), signed.Method, signed.URL, bytes.NewReader(payload))
	require.NoError(t, err)
	copyLocalStackPresignedHeaders(request, signed.Headers)

	return request
}

// copyLocalStackPresignedHeaders leaves Host to the HTTP transport and copies other headers.
func copyLocalStackPresignedHeaders(request *http.Request, headers http.Header) {
	for name, values := range headers {
		if strings.EqualFold(name, "host") {
			continue
		}

		request.Header[name] = append([]string(nil), values...)
	}
}
