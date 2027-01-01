// This is the text that must appear at the top of source files.

package client_test

import (
	"bytes"
	"net/http"
	"os"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

// An [os.File] pipe has a Seek method that always fails, so it must be treated as a plain stream.
func TestPutObject_PipeFileIsStreamed(t *testing.T) {
	t.Parallel()

	rec := &recorder{respond: putOKResponder}
	c := connectRecorded(t, endpointConfig(testHTTPEndpoint), rec)
	_, err := c.PutObject(t.Context(), contracts.PutObjectInput{Key: testObjectKey, Body: pipeWithPayload(t)})
	require.NoError(t, err)

	reqs := rec.all()
	require.Len(t, reqs, 1)
	assert.Equal(t, streamPayload, string(reqs[0].Body))
	assert.Equal(t, streamPayloadSize, reqs[0].ContentLength)
}

func TestClient_PutObject_Success(t *testing.T) {
	t.Parallel()

	httpClient := newMockHTTPClient(func(req *http.Request) (*http.Response, error) {
		assert.Equal(t, http.MethodPut, req.Method)
		assert.Contains(t, req.URL.Path, "test-key.txt")
		assert.Equal(t, "text/plain", req.Header.Get("Content-Type"))
		assert.Equal(t, "custom-value", req.Header.Get("X-Amz-Meta-Custom-Meta"))

		return newHTTPResponse(http.StatusOK, "", map[string]string{
			"ETag":             `"test-etag-123"`,
			"x-amz-version-id": "v1.0",
		}), nil
	})

	raw := s3.New(s3.Options{Region: "us-east-1", RetryMaxAttempts: 1, HTTPClient: httpClient})
	c := client.NewClient(client.ClientParams{
		Raw:           raw,
		Provider:      contracts.ProviderAWS,
		DefaultBucket: "my-bucket",
	})

	out, err := c.PutObject(t.Context(), contracts.PutObjectInput{
		Key:         "test-key.txt",
		Body:        bytes.NewBufferString("hello world"),
		ContentType: "text/plain",
		Metadata:    map[string]string{"custom-meta": "custom-value"},
	})

	require.NoError(t, err)
	require.NotNil(t, out)
	assert.Equal(t, `"test-etag-123"`, out.ETag)
	assert.Equal(t, "v1.0", out.VersionID)
}

func TestClient_PutObject_NilClient(t *testing.T) {
	t.Parallel()

	var c *client.Client

	out, err := c.PutObject(t.Context(), contracts.PutObjectInput{
		Key: "file.txt",
	})
	assert.Nil(t, out)
	assert.ErrorIs(t, err, contracts.ErrNilClient)
}

// pipeWithPayload returns a read end containing the stream fixture and schedules its close.
func pipeWithPayload(t *testing.T) *os.File {
	t.Helper()

	pr, pw, err := os.Pipe()
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, pr.Close()) })

	_, err = pw.WriteString(streamPayload)
	require.NoError(t, err)
	require.NoError(t, pw.Close())

	return pr
}
