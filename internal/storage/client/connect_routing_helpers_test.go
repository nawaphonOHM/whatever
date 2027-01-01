// This is the text that must appear at the top of source files.

package client_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// capturedRequest records routing and signing information from a mock request.
	capturedRequest struct {
		Host   string
		Path   string
		Scheme string
		Auth   string
	}
)

// captureRequest captures a request and supplies the SDK with an empty response body.
func captureRequest(dst *capturedRequest) func(*http.Request) (*http.Response, error) {
	return func(req *http.Request) (*http.Response, error) {
		dst.Host = req.URL.Host
		dst.Path = req.URL.Path
		dst.Scheme = req.URL.Scheme
		dst.Auth = req.Header.Get("Authorization")

		return newHTTPResponse(http.StatusOK, "", nil), nil
	}
}

// testConfigWithKeys provides explicit credentials for signed routing tests.
func testConfigWithKeys() *config.Config {
	cfg := config.DefaultConfig()

	cfg.Bucket = testBucket
	cfg.AccessKeyID = testAccessKey
	cfg.SecretAccessKey = testSecretKey

	return cfg
}

// headWithConfig records a signed HEAD request and returns its configured client.
func headWithConfig(t *testing.T, cfg *config.Config, got *capturedRequest) *client.Client {
	t.Helper()

	// The SDK owns and closes the response produced by the mock transport.
	httpClient := newMockHTTPClient(captureRequest(got))
	storageClient, err := client.ConnectWithConfig(
		t.Context(),
		cfg,
		client.WithHTTPClient(httpClient),
		client.WithSkipProbe(true),
	)
	require.NoError(t, err)

	_, err = storageClient.HeadObject(t.Context(), contracts.HeadObjectInput{Key: testObjectKey})
	require.NoError(t, err)

	return storageClient
}

// connectRoutingError exercises configuration validation without performing a probe.
func connectRoutingError(t *testing.T, cfg *config.Config) error {
	t.Helper()

	httpClient := newMockHTTPClient(func(*http.Request) (*http.Response, error) {
		return newHTTPResponse(http.StatusOK, "", nil), nil
	})
	_, err := client.ConnectWithConfig(t.Context(), cfg, client.WithHTTPClient(httpClient), client.WithSkipProbe(true))

	return err
}

// assertSignedRequest checks the resolved address and the presence of a SigV4 signature.
func assertSignedRequest(t *testing.T, got capturedRequest, host, path string) {
	t.Helper()

	assert.Equal(t, host, got.Host)
	assert.Equal(t, path, got.Path)
	assert.Contains(t, got.Auth, sigV4Algorithm)
}
