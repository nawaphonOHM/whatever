package client_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnect_Routing_AWSPrivateLinkEndpoint(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = "https://bucket.vpce-1a2b-3c4d.s3.us-east-1.vpce.amazonaws.com"
	options := buildRoutingOptions(t, cfg, contracts.ProviderAWS)
	require.NotNil(t, options.BaseEndpoint)
	assert.Equal(t, cfg.Endpoint, *options.BaseEndpoint)
	assert.False(t, options.UsePathStyle)
}

func TestConnect_Routing_AWSFIPSEndpoint(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = "https://s3-fips.us-east-1.amazonaws.com"
	options := buildRoutingOptions(t, cfg, contracts.ProviderAWS)
	require.NotNil(t, options.BaseEndpoint)
	assert.Equal(t, cfg.Endpoint, *options.BaseEndpoint)
	assert.False(t, options.UsePathStyle)
}

func TestConnect_Routing_AWSThreePartEndpoint(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = "https://mybucket.s3.us-east-1.amazonaws.com"
	options := buildRoutingOptions(t, cfg, contracts.ProviderAWS)
	assert.Nil(t, options.BaseEndpoint)
	assert.False(t, options.UsePathStyle)
}

func TestConnect_Routing_AWSInsecureEndpoint(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = "https://s3.amazonaws.com"
	cfg.Insecure = true
	options := buildRoutingOptions(t, cfg, contracts.ProviderAWS)
	require.NotNil(t, options.BaseEndpoint)
	assert.Equal(t, "http://s3.amazonaws.com", *options.BaseEndpoint)
}

func TestConnect_Routing_AWSCustomPortEndpoint(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = "https://s3.amazonaws.com:8443"
	options := buildRoutingOptions(t, cfg, contracts.ProviderAWS)
	require.NotNil(t, options.BaseEndpoint)
	assert.Equal(t, cfg.Endpoint, *options.BaseEndpoint)
}

func TestConnect_Routing_AWSPathPrefixEndpoint(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = "https://s3.amazonaws.com/proxy/s3"
	options := buildRoutingOptions(t, cfg, contracts.ProviderAWS)
	require.NotNil(t, options.BaseEndpoint)
	assert.Equal(t, cfg.Endpoint, *options.BaseEndpoint)
}
