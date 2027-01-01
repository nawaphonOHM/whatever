// This is the text that must appear at the top of source files.

package client_test

import (
	"bytes"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
)

type (
	// mockTransport delegates HTTP requests to a test-provided callback.
	mockTransport struct {
		roundTrip func(*http.Request) (*http.Response, error)
	}
)

const (
	testHTTPEndpoint     = "http://localhost:9000"
	testHTTPSEndpoint    = "https://minio.internal.net"
	testAccessKey        = "AKIAIOSFODNN7EXAMPLE"
	testSecretKey        = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
	testBucket           = "mybucket"
	testObjectKey        = "k"
	testVirtualPath      = "/k"
	testPathStylePath    = "/mybucket/k"
	testAWSRegionSE      = "ap-southeast-1"
	testAWSRegionalHost  = "mybucket.s3.ap-southeast-1.amazonaws.com"
	testAWSVirtualHost   = "mybucket.s3.us-east-1.amazonaws.com"
	testMinioPort        = 9000
	testMinioHost        = "localhost:9000"
	sigV4Algorithm       = "AWS4-HMAC-SHA256"
	testPresignExpiry5m  = 5 * time.Minute
	testPresignExpiry15m = 15 * time.Minute
	testPresignExpiry20m = 20 * time.Minute
)

// RoundTrip implements http.RoundTripper using the configured callback.
func (m mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return m.roundTrip(req)
}

// newMockHTTPClient constructs a client backed by a test callback.
func newMockHTTPClient(fn func(*http.Request) (*http.Response, error)) *http.Client {
	return &http.Client{
		Transport: mockTransport{roundTrip: fn},
	}
}

// newHTTPResponse constructs an in-memory response for the mock transport.
func newHTTPResponse(statusCode int, body string, headers map[string]string) *http.Response {
	resp := &http.Response{
		StatusCode: statusCode,
		Status:     http.StatusText(statusCode),
		Body:       io.NopCloser(bytes.NewBufferString(body)),
		Header:     make(http.Header),
	}
	for k, v := range headers {
		resp.Header.Set(k, v)
	}

	return resp
}

// buildRawClientForTest creates an S3 client that uses the supplied transport.
func buildRawClientForTest(httpClient *http.Client) *s3.Client {
	return s3.New(s3.Options{
		Region:           "us-east-1",
		RetryMaxAttempts: 1,
		HTTPClient:       httpClient,
	})
}

// disableRetries keeps mock requests deterministic.
func disableRetries(o *s3.Options) {
	o.RetryMaxAttempts = 1
}

// connectOptions configures a mock transport and avoids startup probing and retries.
func connectOptions(httpClient *http.Client) []client.Option {
	return []client.Option{
		client.WithHTTPClient(httpClient),
		client.WithSkipProbe(true),
		client.WithDriverOptions(disableRetries),
	}
}

// connectOptionsFn adapts a request callback into connection options.
func connectOptionsFn(fn func(*http.Request) (*http.Response, error)) []client.Option {
	return connectOptions(newMockHTTPClient(fn))
}

// endpointConfig supplies test credentials and the requested endpoint.
func endpointConfig(endpoint string) *config.Config {
	cfg := testConfigWithKeys()

	cfg.Endpoint = endpoint
	return cfg
}

// connectRecorded connects a client whose requests are captured by rec.
func connectRecorded(t *testing.T, cfg *config.Config, rec *recorder) *client.Client {
	t.Helper()

	c, err := client.ConnectWithConfig(t.Context(), cfg, connectOptions(rec.httpClient())...)
	require.NoError(t, err)

	return c
}
