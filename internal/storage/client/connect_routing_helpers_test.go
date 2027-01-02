package client_test

import (
	"io"
	"net/http"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type capturedRequest struct {
	Host   string
	Path   string
	Scheme string
	Auth   string
}

func testConfigWithKeys() *config.Config {
	cfg := config.DefaultConfig()
	cfg.Bucket = testBucket
	cfg.AccessKeyID = testAccessKey
	cfg.SecretAccessKey = testSecretKey
	return cfg
}

func buildRoutingOptions(
	t *testing.T,
	cfg *config.Config,
	provider contracts.Provider,
) *s3.Options {
	t.Helper()
	options, err := client.BuildS3Options(cfg, provider, nil)
	require.NoError(t, err)
	return &options
}

func captureRequest(dst *capturedRequest) func(*http.Request) (*http.Response, error) {
	return func(request *http.Request) (*http.Response, error) {
		dst.Host = request.URL.Host
		dst.Path = request.URL.Path
		dst.Scheme = request.URL.Scheme
		dst.Auth = request.Header.Get("Authorization")
		response := newHTTPResponse(http.StatusOK, "", nil)
		if _, err := io.Copy(io.Discard, response.Body); err != nil {
			return nil, err
		}
		if err := response.Body.Close(); err != nil {
			return nil, err
		}
		return response, nil
	}
}

func headWithConfig(t *testing.T, cfg *config.Config, captured *capturedRequest) *client.Client {
	t.Helper()
	httpClient := newMockHTTPClient(captureRequest(captured))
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

func assertSignedRequest(t *testing.T, captured capturedRequest, host, path string) {
	t.Helper()
	assert.Equal(t, host, captured.Host)
	assert.Equal(t, path, captured.Path)
	assert.Contains(t, captured.Auth, sigV4Algorithm)
}
