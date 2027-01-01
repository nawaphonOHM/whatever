//go:build testcontainers

// This is the text that must appear at the top of source files.

package storage_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

const (
	// presignedURLExpiry leaves enough time to complete the local HTTP round trip.
	presignedURLExpiry = 5 * time.Minute
)

func TestLocalStackPresignedHTTPRoundTrip(t *testing.T) {
	requireSharedLocalStack(t)

	key := localStackObjectKey(t, "presigned")
	cleanupLocalStackObject(t, key)

	payload := []byte("uploaded through a presigned URL")
	put := createLocalStackPresignedPut(t, key)
	uploadLocalStackPresignedPayload(t, put, payload)

	get := createLocalStackPresignedGet(t, key)
	assertLocalStackPresignedPayload(t, get, payload)
}

// createLocalStackPresignedPut verifies the method and content type of the signed upload.
func createLocalStackPresignedPut(t *testing.T, key string) *storage.PresignedURL {
	t.Helper()

	put, err := sharedStorage.PresignPutObject(t.Context(), storage.PresignPutObjectInput{
		Key: key, ContentType: "text/plain", ExpiresIn: presignedURLExpiry,
	})
	require.NoError(t, err)
	require.Equal(t, http.MethodPut, put.Method)
	require.Equal(t, []string{"text/plain"}, put.Headers["Content-Type"])

	return put
}

// createLocalStackPresignedGet verifies the method of the signed download.
func createLocalStackPresignedGet(t *testing.T, key string) *storage.PresignedURL {
	t.Helper()

	get, err := sharedStorage.PresignGetObject(t.Context(), storage.PresignGetObjectInput{
		Key: key, ExpiresIn: presignedURLExpiry,
	})
	require.NoError(t, err)
	require.Equal(t, http.MethodGet, get.Method)

	return get
}

// uploadLocalStackPresignedPayload uploads bytes using the signed request.
func uploadLocalStackPresignedPayload(t *testing.T, signed *storage.PresignedURL, payload []byte) {
	t.Helper()

	status, _ := sendLocalStackPresignedRequest(t, signed, payload)
	require.Equal(t, http.StatusOK, status)
}

// assertLocalStackPresignedPayload downloads and checks the signed object.
func assertLocalStackPresignedPayload(t *testing.T, signed *storage.PresignedURL, want []byte) {
	t.Helper()

	status, got := sendLocalStackPresignedRequest(t, signed, nil)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, want, got)
}
