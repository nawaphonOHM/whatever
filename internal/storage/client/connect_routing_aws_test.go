package client_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

func TestConnect_Routing_AWSURLDerivedRegion(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = "https://s3.ap-southeast-1.amazonaws.com"
	options := assertRoutingOptions(t, cfg, contracts.ProviderAWS, "", false)
	assert.Equal(t, "ap-southeast-1", options.Region)
}

func TestConnect_Routing_AWSURLDerivedRegionTrailingDot(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = "https://s3.eu-west-1.amazonaws.com."
	options := assertRoutingOptions(t, cfg, contracts.ProviderAWS, "", false)
	assert.Equal(t, "eu-west-1", options.Region)
}

func TestConnect_Routing_AWSBucketURLDerivedRegion(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "https://mybucket.s3.ap-southeast-1.amazonaws.com"
	options := assertRoutingOptions(t, cfg, contracts.ProviderAWS, "", false)
	assert.Equal(t, "ap-southeast-1", options.Region)
}

func TestConnect_Routing_AWSBucketURLDerivedRegionTrailingDot(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "https://mybucket.s3.eu-west-1.amazonaws.com."
	options := assertRoutingOptions(t, cfg, contracts.ProviderAWS, "", false)
	assert.Equal(t, "eu-west-1", options.Region)
}

func TestConnect_Routing_AWSRegionConflict(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Region = "us-west-2"
	cfg.Endpoint = "https://s3.ap-southeast-1.amazonaws.com"
	_, err := client.BuildS3Options(cfg, contracts.ProviderAWS, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "region mismatch")
}
