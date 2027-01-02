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

func testConfigWithKeys() *config.Config {
	cfg := config.DefaultConfig()
	cfg.Bucket = testBucket
	cfg.AccessKeyID = testAccessKey
	cfg.SecretAccessKey = testSecretKey
	return cfg
}

func buildRoutingOptions(
	t *testing.T,
	cfg *config.Config,
	provider contracts.Provider,
) *s3.Options {
	t.Helper()
	options, err := client.BuildS3Options(cfg, provider, nil)
	require.NoError(t, err)
	return &options
}

func assertRoutingOptions(
	t *testing.T,
	cfg *config.Config,
	provider contracts.Provider,
	wantBaseEndpoint string,
	wantPathStyle bool,
) *s3.Options {
	t.Helper()
	options := buildRoutingOptions(t, cfg, provider)
	assertBaseEndpoint(t, options.BaseEndpoint, wantBaseEndpoint)
	assert.Equal(t, wantPathStyle, options.UsePathStyle)
	return options
}
