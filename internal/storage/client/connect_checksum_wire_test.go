// This is the text that must appear at the top of source files.

package client_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

func TestPutObject_GCS_WireNoUnsolicitedChecksums(t *testing.T) {
	t.Parallel()

	cfgEp := testConfigWithKeys()

	cfgEp.Endpoint = gcsServiceEndpoint
	assertNoChecksumHeaders(t, executePut(t, cfgEp))

	cfgURL := testConfigWithKeys()

	cfgURL.BucketURL = "https://mybucket.storage.googleapis.com"
	assertNoChecksumHeaders(t, executePut(t, cfgURL))
}

func TestPutObject_S3Compatible_WireNoUnsolicitedChecksums(t *testing.T) {
	t.Parallel()

	cfgEp := testConfigWithKeys()

	cfgEp.Endpoint = "https://minio.internal.net"
	assertNoChecksumHeaders(t, executePut(t, cfgEp))

	cfgURL := testConfigWithKeys()

	cfgURL.BucketURL = "https://localhost:9000/mybucket"
	assertNoChecksumHeaders(t, executePut(t, cfgURL))
}

func TestPutObject_AWS_WireAddsChecksumTrailerContrast(t *testing.T) {
	setAWSEnvCredentials(t)

	cfg := config.DefaultConfig()

	cfg.Bucket = testBucket
	cfg.Region = "us-east-1"

	req := executePut(t, cfg)
	assert.Contains(t, req.Header.Get("Content-Encoding"), "aws-chunked")
	assert.Equal(t, "x-amz-checksum-crc32", req.Header.Get("X-Amz-Trailer"))
	assert.Equal(t, "STREAMING-UNSIGNED-PAYLOAD-TRAILER", req.Header.Get("X-Amz-Content-Sha256"))
}

// assertNoChecksumHeaders checks that compatibility requests do not add trailers.
func assertNoChecksumHeaders(t *testing.T, req *recordedRequest) {
	t.Helper()
	assert.Empty(t, req.Header.Get("X-Amz-Sdk-Checksum-Algorithm"))
	assert.Empty(t, req.Header.Get("X-Amz-Trailer"))
	assert.Empty(t, req.Header.Get("X-Amz-Checksum-Crc32"))
	assert.Empty(t, req.Header.Get("X-Amz-Checksum-Crc32c"))
	assert.Empty(t, req.Header.Get("X-Amz-Checksum-Sha1"))
	assert.Empty(t, req.Header.Get("X-Amz-Checksum-Sha256"))
	assert.NotContains(t, req.Header.Get("Content-Encoding"), "aws-chunked")
	assert.NotContains(t, req.Header.Get("X-Amz-Content-Sha256"), "TRAILER")
	assert.Empty(t, req.Header.Get("X-Amz-Decoded-Content-Length"))
}

// executePut captures the single wire request produced by a successful upload.
func executePut(t *testing.T, cfg *config.Config) *recordedRequest {
	t.Helper()

	rec := &recorder{respond: putOKResponder}
	c := connectRecorded(t, cfg, rec)
	_, err := c.PutObject(t.Context(), contracts.PutObjectInput{
		Key:  testObjectKey,
		Body: strings.NewReader("sample payload data"),
	})
	require.NoError(t, err)

	requests := rec.all()
	require.Len(t, requests, 1)

	return &requests[0]
}
