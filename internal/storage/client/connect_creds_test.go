package client_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

func isolateAWSEnv(t *testing.T) {
	t.Helper()
	t.Setenv("AWS_CONFIG_FILE", "/nonexistent/path/config")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/nonexistent/path/credentials")
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	t.Setenv("AWS_ENDPOINT_URL", "")
	t.Setenv("AWS_ENDPOINT_URL_S3", "")
	t.Setenv("AWS_REQUEST_CHECKSUM_CALCULATION", "")
	t.Setenv("AWS_RESPONSE_CHECKSUM_VALIDATION", "")
}

func setAWSEnvCredentials(t *testing.T) {
	t.Helper()
	isolateAWSEnv(t)
	t.Setenv("AWS_ACCESS_KEY_ID", testAccessKey)
	t.Setenv("AWS_SECRET_ACCESS_KEY", testSecretKey)
}

func connectWithoutProbe(t *testing.T, cfg *config.Config) *client.Client {
	t.Helper()
	storageClient, err := client.ConnectWithConfig(t.Context(), cfg, client.WithSkipProbe(true))
	require.NoError(t, err)
	return storageClient
}

func assertClientAccessKey(t *testing.T, storageClient *client.Client, want string) {
	t.Helper()
	credentials, err := storageClient.RawClient().Options().Credentials.Retrieve(t.Context())
	require.NoError(t, err)
	assert.Equal(t, want, credentials.AccessKeyID)
}

func TestConnect_DefaultCredentialChain_LoadsCredentials(t *testing.T) {
	setAWSEnvCredentials(t)
	cfg := config.DefaultConfig()
	cfg.Bucket = testBucket
	cfg.Region = testAWSRegionSE
	storageClient := connectWithoutProbe(t, cfg)
	assertClientAccessKey(t, storageClient, testAccessKey)
	assert.Equal(t, testAWSRegionSE, storageClient.RawClient().Options().Region)
}

func TestConnect_DefaultCredentialChain_Presign(t *testing.T) {
	setAWSEnvCredentials(t)
	cfg := config.DefaultConfig()
	cfg.Bucket = testBucket
	storageClient := connectWithoutProbe(t, cfg)
	out, err := storageClient.PresignPutObject(t.Context(), contracts.PresignPutObjectInput{
		Key:         "upload.png",
		ContentType: "image/png",
		ExpiresIn:   testPresignExpiry15m,
	})
	require.NoError(t, err)
	assert.Contains(t, out.URL, "upload.png")
	assert.Contains(t, out.URL, sigV4Algorithm)
}

func TestConnect_LoadDefaultConfig_InvalidProfile(t *testing.T) {
	isolateAWSEnv(t)
	t.Setenv("AWS_PROFILE", "doesnotexist_profile_xyz")
	cfg := config.DefaultConfig()
	cfg.Bucket = testBucket
	_, err := client.ConnectWithConfig(
		t.Context(),
		cfg,
		client.WithSkipProbe(true),
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to load AWS default config")
}

func TestConnect_StaticKeysOverrideEnvCredentials(t *testing.T) {
	isolateAWSEnv(t)
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAENVCREDENTIALS")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "env-secret")
	cfg := testConfigWithKeys()
	storageClient := connectWithoutProbe(t, cfg)
	assertClientAccessKey(t, storageClient, testAccessKey)
}
