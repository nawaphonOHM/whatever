// This is the text that must appear at the top of source files.

package client_test

import (
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// trackingRoutingBody records when the SDK closes the mock response.
	trackingRoutingBody struct {
		io.ReadCloser
		closed bool
	}
)

// Close records closure and forwards it to the original body.
func (body *trackingRoutingBody) Close() error {
	body.closed = true
	return body.ReadCloser.Close()
}

// TestConnect_Routing_HeadClosesResponse verifies that the SDK owns the mock HEAD response.
func TestConnect_Routing_HeadClosesResponse(t *testing.T) {
	t.Parallel()

	var (
		got  capturedRequest
		body *trackingRoutingBody
	)

	capture := captureRequest(&got)
	httpClient := newMockHTTPClient(func(req *http.Request) (*http.Response, error) {
		resp, err := capture(req)
		if err != nil {
			return nil, err
		}

		body = &trackingRoutingBody{ReadCloser: resp.Body}
		resp.Body = body

		return resp, nil
	})
	storageClient, err := client.ConnectWithConfig(
		t.Context(), testConfigWithKeys(), client.WithHTTPClient(httpClient), client.WithSkipProbe(true),
	)
	require.NoError(t, err)

	_, err = storageClient.HeadObject(t.Context(), contracts.HeadObjectInput{Key: testObjectKey})
	require.NoError(t, err)
	require.NotNil(t, body)
	assert.True(t, body.closed, "SDK must close the mock response body")
}

// TestConnect_Routing_AWSRegional resolves the global endpoint to the chosen region.
// Credentials and the checksum configuration remain attached to the client.
func TestConnect_Routing_AWSRegional(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Region = testAWSRegionSE
	cfg.Endpoint = "https://s3.amazonaws.com"

	var got capturedRequest

	c := headWithConfig(t, cfg, &got)
	assertSignedRequest(t, got, testAWSRegionalHost, testVirtualPath)
	assert.Contains(t, got.Auth, testAccessKey)
	assertWhenSupportedChecksum(t, c.RawClient().Options())
}

// TestConnect_Routing_AWSBucketURL avoids adding the bucket hostname twice.
// This covers an already virtual-hosted URL supplied by a caller.
func TestConnect_Routing_AWSBucketURL(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.BucketURL = "https://mybucket.s3.us-east-1.amazonaws.com"

	var got capturedRequest

	c := headWithConfig(t, cfg, &got)
	assertSignedRequest(t, got, "mybucket.s3.us-east-1.amazonaws.com", testVirtualPath)
	assert.NotContains(t, got.Host, "mybucket.mybucket.")
	assertWhenSupportedChecksum(t, c.RawClient().Options())
}

// TestConnect_Routing_GCSPathStyle signs GCS requests using a bucket path.
func TestConnect_Routing_GCSPathStyle(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Endpoint = gcsServiceEndpoint

	var got capturedRequest

	c := headWithConfig(t, cfg, &got)
	assertSignedRequest(t, got, "storage.googleapis.com", testPathStylePath)
	assert.Equal(t, "https", got.Scheme)
	assertWhenRequiredChecksum(t, c.RawClient().Options())
}

// TestConnect_Routing_GCSBucketURL avoids duplicating the bucket in the path.
func TestConnect_Routing_GCSBucketURL(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.BucketURL = gcsServiceEndpoint + "/" + testBucket

	var got capturedRequest

	c := headWithConfig(t, cfg, &got)
	assertSignedRequest(t, got, "storage.googleapis.com", testPathStylePath)
	assert.NotEqual(t, "/mybucket/mybucket/k", got.Path)
	assertWhenRequiredChecksum(t, c.RawClient().Options())
}

// TestConnect_Routing_MinioPathStyle uses path-style requests and required checksums.
func TestConnect_Routing_MinioPathStyle(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Endpoint = "https://minio.internal.net"

	var got capturedRequest

	c := headWithConfig(t, cfg, &got)
	assertSignedRequest(t, got, "minio.internal.net", testPathStylePath)
	assertWhenRequiredChecksum(t, c.RawClient().Options())
}

// TestConnect_Routing_LocalhostPathStyle honors the local port and insecure scheme.
// The bucket is placed in the path instead of becoming a localhost subdomain.
func TestConnect_Routing_LocalhostPathStyle(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Endpoint = "localhost"
	cfg.Port = testMinioPort
	cfg.Insecure = true

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assertSignedRequest(t, got, testMinioHost, testPathStylePath)
	assert.Equal(t, "http", got.Scheme)
}

// TestConnect_Routing_CustomS3LabelEndpoint keeps an S3-like custom host intact.
func TestConnect_Routing_CustomS3LabelEndpoint(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Endpoint = "https://s3.minio.internal.net"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "s3.minio.internal.net", got.Host)
	assert.Equal(t, testPathStylePath, got.Path)
	assert.Contains(t, got.Auth, sigV4Algorithm)
}
