// This is the text that must appear at the top of source files.

package client_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestConnect_Routing_AWSURLDerivedRegion signs with the region in the endpoint.
// This also verifies that the bucket is routed using virtual-host style.
func TestConnect_Routing_AWSURLDerivedRegion(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Endpoint = "https://s3.ap-southeast-1.amazonaws.com"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assertSignedRequest(t, got, "mybucket.s3.ap-southeast-1.amazonaws.com", testVirtualPath)
	assert.Contains(t, got.Auth, "ap-southeast-1")
}

// TestConnect_Routing_AWSURLDerivedRegionTrailingDot normalizes a trailing DNS dot.
func TestConnect_Routing_AWSURLDerivedRegionTrailingDot(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Endpoint = "https://s3.eu-west-1.amazonaws.com."

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assertSignedRequest(t, got, "mybucket.s3.eu-west-1.amazonaws.com", testVirtualPath)
	assert.Contains(t, got.Auth, "eu-west-1")
}

// TestConnect_Routing_AWSBucketURLDerivedRegion derives the region from a bucket URL.
func TestConnect_Routing_AWSBucketURLDerivedRegion(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.BucketURL = "https://mybucket.s3.ap-southeast-1.amazonaws.com"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assertSignedRequest(t, got, "mybucket.s3.ap-southeast-1.amazonaws.com", testVirtualPath)
	assert.Contains(t, got.Auth, "ap-southeast-1")
}

// TestConnect_Routing_AWSBucketURLDerivedRegionTrailingDot normalizes bucket hostnames.
func TestConnect_Routing_AWSBucketURLDerivedRegionTrailingDot(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.BucketURL = "https://mybucket.s3.eu-west-1.amazonaws.com."

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assertSignedRequest(t, got, "mybucket.s3.eu-west-1.amazonaws.com", testVirtualPath)
	assert.Contains(t, got.Auth, "eu-west-1")
}

// TestConnect_Routing_AWSRegionConflict rejects conflicting configured and endpoint regions.
// Validation must fail before attempting any network probe.
func TestConnect_Routing_AWSRegionConflict(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Region = "us-west-2"
	cfg.Endpoint = "https://s3.ap-southeast-1.amazonaws.com"

	err := connectRoutingError(t, cfg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "region mismatch")
}
