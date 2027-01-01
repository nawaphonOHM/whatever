// This is the text that must appear at the top of source files.

package client

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
)

const (
	// secSecretKey is a sentinel for secret-key leakage.
	secSecretKey = "SUPER_SECRET_KEY_999"
	// secSessionToken is a sentinel for session-token leakage.
	secSessionToken = "SESSION_TOKEN_SENSITIVE_SENTINEL_777"
	// secToken is a sentinel for query-token leakage.
	secToken = "token_xyz_do_not_log"
	// secPassword is a sentinel for URL password leakage.
	secPassword = "pass_sensitive_123"
	// secFragment is a sentinel for URL fragment leakage.
	secFragment = "frag_secret_part"
	// secHashFrag adds the fragment delimiter to the fragment sentinel.
	secHashFrag = "#" + secFragment
	// secAt separates URL userinfo from the host.
	secAt = "@"

	// secTestBucket identifies the bucket used by redaction tests.
	secTestBucket = "test-bucket"
	// secTestRegion supplies the region for redaction tests.
	secTestRegion = "us-east-1"
	// secTestAccessKey supplies a static access key for redaction tests.
	secTestAccessKey = "test-access-key-id"

	// secHostMinio is the expected sanitized MinIO host.
	secHostMinio = "minio.internal"
	// secAdminPrefix starts an endpoint containing admin userinfo.
	secAdminPrefix = "https://admin:"
	// secUserPrefix starts a bucket URL containing userinfo.
	secUserPrefix = "user:"
	// secProviderS3 is the expected provider for custom endpoints.
	secProviderS3 = "s3-compatible"

	// secLogEvalDetect identifies the provider detection diagnostic record.
	secLogEvalDetect = "evaluating storage provider detection"
	// secLogInspectHost identifies the inspected host field.
	secLogInspectHost = "inspected_host"
	// secLogDetectProv identifies the detected provider field.
	secLogDetectProv = "detected_provider"
)

// securityTestConfig constructs a configuration containing all redaction sentinels.
func securityTestConfig() *config.Config {
	cfg := config.DefaultConfig()

	cfg.Bucket = secTestBucket
	cfg.Region = secTestRegion
	cfg.AccessKeyID = secTestAccessKey
	cfg.SecretAccessKey = secSecretKey
	cfg.SessionToken = secSessionToken
	cfg.Endpoint = secAdminPrefix + secPassword + secAt + secHostMinio + ":9000/data?" + secToken + secHashFrag
	cfg.BucketURL = "https://user:" + secPassword + "@bucket.storage.googleapis.com?" + secToken + secHashFrag

	return cfg
}

// assertNoSensitiveDataInOutput checks the full log for credential and URL sentinels.
func assertNoSensitiveDataInOutput(t *testing.T, rawOutput string) {
	t.Helper()
	assert.NotContains(t, rawOutput, secSecretKey)
	assert.NotContains(t, rawOutput, secSessionToken)
	assert.NotContains(t, rawOutput, secToken)
	assert.NotContains(t, rawOutput, secPassword)
	assert.NotContains(t, rawOutput, secFragment)
}

// assertErrorNoSecrets requires an error and checks it for sensitive sentinels.
func assertErrorNoSecrets(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	assert.NotContains(t, err.Error(), secSecretKey)
	assert.NotContains(t, err.Error(), secPassword)
	assert.NotContains(t, err.Error(), secToken)
}

// assertMalformedRejection checks validation and connection errors as well as logs.
func assertMalformedRejection(t *testing.T, cfg *config.Config, rawOutput string, connErr error) {
	t.Helper()
	assertErrorNoSecrets(t, connErr)
	assertErrorNoSecrets(t, cfg.Validate())
	assertNoSensitiveDataInOutput(t, rawOutput)
}

// assertSecurityLogEntries checks sanitized detection fields and the authentication mode.
func assertSecurityLogEntries(t *testing.T, entries []map[string]any) {
	t.Helper()

	detectLog := findStorageLog(entries, secLogEvalDetect)
	require.NotNil(t, detectLog)
	assert.Equal(t, "https://minio.internal:9000/data", detectLog["raw_endpoint"])
	assert.Equal(t, "https://bucket.storage.googleapis.com", detectLog["raw_bucket_url"])
	assert.Equal(t, secHostMinio, detectLog[secLogInspectHost])
	assert.Equal(t, secProviderS3, detectLog[secLogDetectProv])

	compatLog := findStorageLog(entries, "storage client compatibility configuration")
	require.NotNil(t, compatLog)
	assert.Equal(t, AuthModeStaticCredentials, compatLog["auth_mode"])
}
