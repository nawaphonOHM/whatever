package client_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
	"github.com/stretchr/testify/assert"
)

func TestConnect_Routing_VHostBucketURLWithPrefixAWS(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "https://mybucket.s3.eu-west-1.amazonaws.com/folder/sub"
	options := assertRoutingOptions(t, cfg, contracts.ProviderAWS, "", false)
	assert.Equal(t, "eu-west-1", options.Region)
}

func TestConnect_Routing_VHostBucketURLWithPrefixGCS(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "https://mybucket.storage.googleapis.com/folder/"
	assertRoutingOptions(t, cfg, contracts.ProviderGCS, gcsServiceEndpoint, true)
}

func TestConnect_Routing_CustomEndpointHostMatchesBucket(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Bucket = "minio"
	cfg.Endpoint = "https://minio.default.svc.cluster.local:9000"
	assertRoutingOptions(t, cfg, contracts.ProviderS3Compatible, cfg.Endpoint, true)
}

func TestConnect_Routing_CustomEndpointProxyPathMatchesBucket(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Bucket = "data"
	cfg.Endpoint = "https://proxy.company.com/data/s3"
	assertRoutingOptions(t, cfg, contracts.ProviderS3Compatible, cfg.Endpoint, true)
}

func TestConnect_Routing_AmbiguousHostAndPathBucket(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Bucket = "data"
	cfg.BucketURL = "https://data.company.com/data"
	assertRoutingOptions(t, cfg, contracts.ProviderS3Compatible, "https://data.company.com", true)
}

func TestConnect_Routing_GCSEndpointWithBucketHost(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Bucket = "mybucket"
	cfg.Endpoint = "https://mybucket.storage.googleapis.com"
	assertRoutingOptions(t, cfg, contracts.ProviderGCS, gcsServiceEndpoint, true)
}

func TestConnect_Routing_AWSWebsiteBucketURL(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "https://mybucket.s3-website-us-east-1.amazonaws.com"
	options := assertRoutingOptions(t, cfg, contracts.ProviderAWS, "", false)
	assert.Equal(t, "us-east-1", options.Region)
}

func TestConnect_Routing_CustomVHostMinioBucketURL(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Bucket = "mybucket"
	cfg.BucketURL = "https://mybucket.minio.internal.net"
	assertRoutingOptions(t, cfg, contracts.ProviderS3Compatible, "https://minio.internal.net", true)
}
