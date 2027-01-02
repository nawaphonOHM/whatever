package client_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
	"github.com/stretchr/testify/assert"
)

func TestConnect_Routing_LegacyDashPathStyleBucketURL(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "https://s3-us-west-2.amazonaws.com/mybucket"
	options := assertRoutingOptions(t, cfg, contracts.ProviderAWS, "", false)
	assert.Equal(t, "us-west-2", options.Region)
}

func TestConnect_Routing_VPCEBucketURLPath(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "https://bucket.vpce-1a2b3c4d-5e6f.s3.us-east-1.vpce.amazonaws.com/mybucket"
	assertRoutingOptions(
		t,
		cfg,
		contracts.ProviderAWS,
		"https://bucket.vpce-1a2b3c4d-5e6f.s3.us-east-1.vpce.amazonaws.com",
		false,
	)
}

func TestConnect_Routing_StroageTypoBucketURL(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "https://stroage.googleapis.com/mybucket"
	assertRoutingOptions(t, cfg, contracts.ProviderS3Compatible, "https://stroage.googleapis.com", true)
}

func TestConnect_Routing_ChinaVPCE(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.Endpoint = "https://bucket.vpce-1.s3.cn-north-1.vpce.amazonaws.com.cn"
	options := assertRoutingOptions(t, cfg, contracts.ProviderAWS, cfg.Endpoint, false)
	assert.Equal(t, "cn-north-1", options.Region)
}

func TestConnect_Routing_Dualstack(t *testing.T) {
	t.Parallel()
	cfg := testConfigWithKeys()
	cfg.BucketURL = "https://mybucket.s3.dualstack.us-east-1.amazonaws.com"
	options := assertRoutingOptions(t, cfg, contracts.ProviderAWS, "", false)
	assert.Equal(t, "us-east-1", options.Region)
}
