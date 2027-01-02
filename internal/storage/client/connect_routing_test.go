package client_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnect_Routing_AWSRegional(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Region = testAWSRegionSE
	cfg.Endpoint = "https://s3.amazonaws.com"
	options := buildRoutingOptions(t, cfg, contracts.ProviderAWS)
	assert.Nil(t, options.BaseEndpoint)
	assert.Equal(t, testAWSRegionSE, options.Region)
	assert.False(t, options.UsePathStyle)
	assertWhenSupportedChecksum(t, *options)
}

func TestConnect_Routing_AWSBucketURL(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "https://mybucket.s3.us-east-1.amazonaws.com"
	options := buildRoutingOptions(t, cfg, contracts.ProviderAWS)
	assert.Nil(t, options.BaseEndpoint)
	assert.False(t, options.UsePathStyle)
	assertWhenSupportedChecksum(t, *options)
}

func TestConnect_Routing_GCSPathStyle(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = gcsServiceEndpoint
	options := buildRoutingOptions(t, cfg, contracts.ProviderGCS)
	require.NotNil(t, options.BaseEndpoint)
	assert.Equal(t, gcsServiceEndpoint, *options.BaseEndpoint)
	assert.True(t, options.UsePathStyle)
	assertWhenRequiredChecksum(t, *options)
}

func TestConnect_Routing_GCSBucketURL(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = gcsServiceEndpoint + "/" + testBucket
	options := buildRoutingOptions(t, cfg, contracts.ProviderGCS)
	require.NotNil(t, options.BaseEndpoint)
	assert.Equal(t, gcsServiceEndpoint, *options.BaseEndpoint)
	assert.True(t, options.UsePathStyle)
	assertWhenRequiredChecksum(t, *options)
}

func TestConnect_Routing_MinioPathStyle(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = "https://minio.internal.net"
	options := buildRoutingOptions(t, cfg, contracts.ProviderS3Compatible)
	require.NotNil(t, options.BaseEndpoint)
	assert.Equal(t, "https://minio.internal.net", *options.BaseEndpoint)
	assert.True(t, options.UsePathStyle)
	assertWhenRequiredChecksum(t, *options)
}

func TestConnect_Routing_LocalhostPathStyle(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = "localhost"
	cfg.Port = testMinioPort
	cfg.Insecure = true
	options := buildRoutingOptions(t, cfg, contracts.ProviderS3Compatible)
	require.NotNil(t, options.BaseEndpoint)
	assert.Equal(t, "http://"+testMinioHost, *options.BaseEndpoint)
	assert.True(t, options.UsePathStyle)
}

func TestConnect_Routing_CustomS3LabelEndpoint(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = "https://s3.minio.internal.net"
	options := buildRoutingOptions(t, cfg, contracts.ProviderS3Compatible)
	require.NotNil(t, options.BaseEndpoint)
	assert.Equal(t, "https://s3.minio.internal.net", *options.BaseEndpoint)
	assert.True(t, options.UsePathStyle)
}
