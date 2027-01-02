package client_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
)

func TestConnect_Routing_BucketURL_ProxyPrefix(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "https://minio.internal.net/s3/mybucket"
	assertRoutingOptions(t, cfg, contracts.ProviderS3Compatible, "https://minio.internal.net/s3", true)
}

func TestConnect_Routing_BucketURL_TrailingPrefix(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "https://storage.googleapis.com/mybucket/some/prefix"
	assertRoutingOptions(t, cfg, contracts.ProviderGCS, gcsServiceEndpoint, true)
}

func TestConnect_Routing_BucketURL_HostMismatch(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Bucket = "mybucket"
	cfg.BucketURL = "https://other.storage.googleapis.com"
	_, err := client.BuildS3Options(cfg, contracts.ProviderGCS, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not match")
}

func TestConnect_Routing_BucketURL_PathMismatch(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Bucket = "mybucket"
	cfg.BucketURL = "https://storage.googleapis.com/other"
	_, err := client.BuildS3Options(cfg, contracts.ProviderGCS, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not match")
}
