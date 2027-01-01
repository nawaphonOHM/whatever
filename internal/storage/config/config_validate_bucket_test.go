// This is the text that must appear at the top of source files.

package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// maxBucketLength is the largest accepted bucket length.
	maxBucketLength = 222
	// overMaxBucketLength exceeds the accepted bucket length by one.
	overMaxBucketLength = 223
)

// TestConfig_Validate_BucketEmpty verifies empty bucket is rejected.
func TestConfig_Validate_BucketEmpty(t *testing.T) {
	cfg := validBaseConfig()

	cfg.Bucket = ""

	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "storage bucket cannot be empty")
}

// TestConfig_Validate_BucketLength verifies bucket length boundary enforcement.
func TestConfig_Validate_BucketLength(t *testing.T) {
	cfg := validBaseConfig()

	cfg.Bucket = "ab"

	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "length must be between")

	cfg.Bucket = strings.Repeat("a", maxBucketLength)
	assert.NoError(t, cfg.Validate())
}

// TestConfig_Validate_BucketLength_OverMax verifies rejection when bucket length exceeds maximum.
func TestConfig_Validate_BucketLength_OverMax(t *testing.T) {
	cfg := validBaseConfig()

	cfg.Bucket = strings.Repeat("a", overMaxBucketLength)

	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "length must be between")
}

// TestConfig_Validate_BucketChars verifies forbidden characters in bucket name.
func TestConfig_Validate_BucketChars(t *testing.T) {
	for _, bad := range []string{"my bucket", "my/bucket", "my\\bucket", "my\tbucket"} {
		cfg := validBaseConfig()

		cfg.Bucket = bad

		err := cfg.Validate()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "contains invalid characters")
	}
}

// TestConfig_Validate_BucketValid verifies compliant bucket names pass.
func TestConfig_Validate_BucketValid(t *testing.T) {
	for _, good := range []string{"abc", "my-bucket", "test.bucket.123", "a-1-b"} {
		cfg := validBaseConfig()

		cfg.Bucket = good
		assert.NoError(t, cfg.Validate())
	}
}

// TestConfig_Validate_MissingSecretAccessKey verifies error when only AccessKeyID is set.
func TestConfig_Validate_MissingSecretAccessKey(t *testing.T) {
	cfg := validBaseConfig()

	cfg.AccessKeyID = "my-key-id"
	cfg.SecretAccessKey = ""

	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "secret access key cannot be empty")
}

// TestConfig_Validate_MissingAccessKeyID verifies error when only SecretAccessKey is set.
func TestConfig_Validate_MissingAccessKeyID(t *testing.T) {
	cfg := validBaseConfig()

	cfg.AccessKeyID = ""
	cfg.SecretAccessKey = "my-secret-key"

	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "access key id cannot be empty")
}

// TestConfig_Validate_CredPairValid verifies consistent credential pairs.
func TestConfig_Validate_CredPairValid(t *testing.T) {
	cfg := validBaseConfig()

	cfg.AccessKeyID = "my-key-id"
	cfg.SecretAccessKey = "my-secret"
	assert.NoError(t, cfg.Validate())

	cfg.AccessKeyID = ""
	cfg.SecretAccessKey = ""
	assert.NoError(t, cfg.Validate())
}

// validBaseConfig returns a valid configuration for validation tests.
func validBaseConfig() *Config {
	cfg := DefaultConfig()

	cfg.Bucket = "valid-bucket-name"
	return cfg
}
