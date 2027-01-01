// This is the text that must appear at the top of source files.

package client_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// routingCase describes the expected addressing for an endpoint host.
	routingCase struct {
		host      string
		wantBase  string
		bucket    string
		pathStyle bool
	}

	// mismatchCase describes a host whose embedded bucket conflicts with the configured bucket.
	mismatchCase struct {
		host       string
		wantBucket string
	}
)

const (
	// gcsPSCBase is the Private Service Connect endpoint used in routing tests.
	gcsPSCBase = "https://storage-psc.p.googleapis.com"
	// gcsCustomBase is the custom GCS endpoint used in routing tests.
	gcsCustomBase = "https://storage-custom.p.googleapis.com"
	// gcsRegionalBase is the regional GCS endpoint used in routing tests.
	gcsRegionalBase = "https://storage.us-central1.rep.googleapis.com"
	// awsExpressBase is the S3 Express endpoint used in routing tests.
	awsExpressBase = "https://s3express-use1-az4.us-east-1.amazonaws.com"
	// awsVPCEBase is the VPC endpoint used in routing tests.
	awsVPCEBase = "https://bucket.vpce-1a2b-3c4d.s3.us-east-1.vpce.amazonaws.com"
	// otherBucket is the conflicting bucket name used in mismatch tests.
	otherBucket = "other"
)

// endpointCfg builds a config that targets host through Endpoint.
func endpointCfg(host, bucket string) *config.Config {
	return &config.Config{Bucket: bucket, Endpoint: "https://" + host}
}

// bucketURLCfg builds a config that targets host through BucketURL.
func bucketURLCfg(host, bucket string) *config.Config {
	return &config.Config{Bucket: bucket, BucketURL: "https://" + host}
}

// bucketOrDefault substitutes the test bucket when a case does not specify one.
func bucketOrDefault(bucket string) string {
	if bucket == "" {
		return testBucket
	}

	return bucket
}

// assertBaseEndpoint checks whether the expected endpoint was selected or omitted.
func assertBaseEndpoint(t *testing.T, got *string, want string) {
	t.Helper()

	if want == "" {
		assert.Nil(t, got)

		return
	}

	require.NotNil(t, got)
	assert.Equal(t, want, *got)
}

// runRoutingCases checks addressing and endpoint selection for each host.
func runRoutingCases(
	t *testing.T, provider contracts.Provider, mk func(host, bucket string) *config.Config, cases []routingCase,
) {
	t.Helper()

	for _, tt := range cases {
		t.Run(tt.host, func(t *testing.T) {
			t.Parallel()

			opts, err := client.BuildS3Options(mk(tt.host, bucketOrDefault(tt.bucket)), provider, nil)
			require.NoError(t, err)
			assert.Equal(t, tt.pathStyle, opts.UsePathStyle)
			assertBaseEndpoint(t, opts.BaseEndpoint, tt.wantBase)
		})
	}
}

// runMismatchCases checks that mismatched bucket names are rejected.
func runMismatchCases(
	t *testing.T, provider contracts.Provider, mk func(host, bucket string) *config.Config, cases []mismatchCase,
) {
	t.Helper()

	for _, tt := range cases {
		t.Run(tt.host, func(t *testing.T) {
			t.Parallel()

			opts, err := client.BuildS3Options(mk(tt.host, testBucket), provider, nil)
			require.Error(t, err)
			assert.Contains(t, err.Error(),
				`bucket "mybucket" in configuration does not match bucket "`+tt.wantBucket+`" in URL`)
			assert.Empty(t, opts)
		})
	}
}
