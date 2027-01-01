// This is the text that must appear at the top of source files.

package client_test

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

func TestBuildS3Options_RegionConflictError(t *testing.T) {
	t.Parallel()

	cases := []struct {
		cfg  *config.Config
		name string
	}{
		{
			name: "endpoint standard host",
			cfg: &config.Config{
				Bucket:   testBucket,
				Region:   "us-west-2",
				Endpoint: "https://s3.ap-southeast-1.amazonaws.com",
			},
		},
		{
			name: "endpoint trailing dot regional host",
			cfg: &config.Config{
				Bucket:   testBucket,
				Region:   "us-west-2",
				Endpoint: "https://s3.eu-west-1.amazonaws.com.",
			},
		},
		{
			name: "bucketURL trailing dot regional host",
			cfg: &config.Config{
				Bucket:    testBucket,
				Region:    "us-west-2",
				BucketURL: "https://mybucket.s3.eu-west-1.amazonaws.com.",
			},
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			opts, err := client.BuildS3Options(tt.cfg, contracts.ProviderAWS, nil)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "region mismatch")
			assert.Equal(t, s3.Options{}, opts)
		})
	}
}

func TestBuildS3Options_BucketURLSubdomainMismatchError(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		Bucket:    testBucket,
		BucketURL: "https://otherbucket.s3.amazonaws.com",
	}
	opts, err := client.BuildS3Options(cfg, contracts.ProviderAWS, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not match")
	assert.Equal(t, s3.Options{}, opts)
}

func TestBuildS3Options_BucketURLPathMismatchError(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		Bucket:    testBucket,
		BucketURL: "https://storage.googleapis.com/otherbucket",
	}
	opts, err := client.BuildS3Options(cfg, contracts.ProviderGCS, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not match")
	assert.Equal(t, s3.Options{}, opts)
}

func TestBuildS3Options_InvalidTargetURLError(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		Bucket:    testBucket,
		BucketURL: "http://invalid host with space",
	}
	opts, err := client.BuildS3Options(cfg, contracts.ProviderAWS, nil)
	require.Error(t, err)
	assert.Equal(t, s3.Options{}, opts)
}

func TestBuildS3Options_InvalidPortError(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		Bucket:   testBucket,
		Endpoint: "http://localhost:99999",
	}
	opts, err := client.BuildS3Options(cfg, contracts.ProviderS3Compatible, nil)
	require.Error(t, err)
	assert.Equal(t, s3.Options{}, opts)
}
