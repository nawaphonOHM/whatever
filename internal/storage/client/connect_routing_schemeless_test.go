package client_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
	"github.com/stretchr/testify/assert"
)

func TestConnect_Routing_SchemelessAWSEndpoint(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = "s3.ap-southeast-1.amazonaws.com"
	options := assertRoutingOptions(t, cfg, contracts.ProviderAWS, "", false)
	assert.Equal(t, "ap-southeast-1", options.Region)
}

func TestConnect_Routing_SchemelessAWSBucketURL(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "mybucket.s3.eu-west-1.amazonaws.com"
	options := assertRoutingOptions(t, cfg, contracts.ProviderAWS, "", false)
	assert.Equal(t, "eu-west-1", options.Region)
}

func TestConnect_Routing_SchemelessGCSPathBucketURL(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "storage.googleapis.com/mybucket"
	assertRoutingOptions(t, cfg, contracts.ProviderGCS, gcsServiceEndpoint, true)
}

func TestConnect_Routing_SchemelessGCSHostBucketURL(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "mybucket.storage.googleapis.com"
	assertRoutingOptions(t, cfg, contracts.ProviderGCS, gcsServiceEndpoint, true)
}

func TestConnect_Routing_SchemelessMinioBucketURL(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "minio.internal.net/mybucket"
	assertRoutingOptions(t, cfg, contracts.ProviderS3Compatible, "https://minio.internal.net", true)
}
