// This is the text that must appear at the top of source files.

package client

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
)

func TestConnect_AcceptedInputsWithSecretPayload_DiagnosticLogsSanitized(t *testing.T) {
	testCases := []struct {
		name              string
		endpoint          string
		bucketURL         string
		bucketName        string
		expectRawEndpoint string
		expectRawBucket   string
		expectHost        string
		expectProvider    string
	}{
		// Absolute URLs must lose userinfo, query parameters, and fragments.
		{
			name: "absolute endpoint and bucket URL with credentials and query",
			endpoint: secAdminPrefix + secPassword + "@" + secHostMinio +
				":9000/data?token=" + secToken + secHashFrag,
			bucketURL: "https://" + secUserPrefix + secPassword +
				"@bucket.storage.googleapis.com?token=" + secToken + secHashFrag,
			expectRawEndpoint: "https://minio.internal:9000/data",
			expectRawBucket:   "https://bucket.storage.googleapis.com",
			expectHost:        secHostMinio,
			expectProvider:    secProviderS3,
		},
		// A nested scheme in the query must not change schemeless URL parsing.
		{
			name: "schemeless endpoint with query scheme separator and nested redirect",
			endpoint: "admin:" + secPassword + "@" + secHostMinio +
				":9000/data?redir=https://other.internal/x&token=" + secToken + secHashFrag,
			bucketURL: secUserPrefix + secPassword +
				"@custom-host:9000/data?r=a://b&token=" + secToken + "#frag://b",
			expectRawEndpoint: "minio.internal:9000/data",
			expectRawBucket:   "custom-host:9000/data",
			expectHost:        secHostMinio,
			expectProvider:    secProviderS3,
		},
		// A virtual-hosted AWS bucket remains detectable after sanitization.
		{
			name:     "schemeless aws bucket URL with credentials",
			endpoint: "",
			bucketURL: secUserPrefix + secPassword +
				"@mybucket.s3.us-east-1.amazonaws.com/data?token=" + secToken,
			bucketName:        "mybucket",
			expectRawEndpoint: "",
			expectRawBucket:   "mybucket.s3.us-east-1.amazonaws.com/data",
			expectHost:        "mybucket.s3.us-east-1.amazonaws.com",
			expectProvider:    "aws",
		},
	}

	for i := range testCases {
		tc := &testCases[i]
		t.Run(tc.name, func(t *testing.T) {
			isolateAWSEnv(t)

			var buf bytes.Buffer

			setStorageTestLogger(t, storageLogModes()[0].debugHandler(&buf))

			cfg := config.DefaultConfig()

			cfg.Bucket = secTestBucket
			if tc.bucketName != "" {
				cfg.Bucket = tc.bucketName
			}

			cfg.Region = secTestRegion
			cfg.AccessKeyID = secTestAccessKey
			cfg.SecretAccessKey = secSecretKey
			cfg.SessionToken = secSessionToken
			cfg.Endpoint = tc.endpoint
			cfg.BucketURL = tc.bucketURL

			_, err := ConnectWithConfig(t.Context(), cfg, WithSkipProbe(true))
			require.NoError(t, err)

			// Check the complete output before inspecting individual diagnostic fields.
			assertNoSensitiveDataInOutput(t, buf.String())

			entries := parseStorageLogs(t, buf.Bytes())
			detectLog := findStorageLog(entries, secLogEvalDetect)
			require.NotNilf(t, detectLog, "diagnostic detection log must be emitted for accepted inputs")
			assert.Equal(t, tc.expectRawEndpoint, detectLog["raw_endpoint"])
			assert.Equal(t, tc.expectRawBucket, detectLog["raw_bucket_url"])
			assert.Equal(t, tc.expectHost, detectLog[secLogInspectHost])
			assert.Equal(t, tc.expectProvider, detectLog[secLogDetectProv])
		})
	}
}
