// This is the text that must appear at the top of source files.

package client

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
)

const (
	// logFieldSeverity names the GCP severity field.
	logFieldSeverity = "severity"
	// msgStorageFail identifies a failed connection log entry.
	msgStorageFail = "failed to connect to storage; exiting abnormally"
	// msgStorageInit identifies the start of client initialization.
	msgStorageInit = "initializing storage client"
	// msgStorageComplete identifies successful client initialization.
	msgStorageComplete = "storage client initialization complete"
)

// assertStorageInitEntryGCP checks the initialization log and its configuration.
func assertStorageInitEntryGCP(t *testing.T, entry map[string]any) {
	t.Helper()

	assertStorageLifecycleEntryGCP(t, entry, msgStorageInit)
}

// assertStorageCompleteEntryGCP checks the completed initialization log.
func assertStorageCompleteEntryGCP(t *testing.T, entry map[string]any) {
	t.Helper()

	assertStorageLifecycleEntryGCP(t, entry, msgStorageComplete)
}

// assertStorageLifecycleEntryGCP verifies fields shared by both lifecycle messages.
func assertStorageLifecycleEntryGCP(t *testing.T, entry map[string]any, message string) {
	t.Helper()

	require.NotNilf(t, entry, "expected %s entry", message)
	assertStorageGCPTimestamp(t, entry)
	assertStorageGCPSeverity(t, entry, "INFO")
	assert.Equal(t, "s3-compatible", entry["provider"])
	assert.Equal(t, "test-bucket", entry["bucket"])
	assert.Equal(t, "ap-southeast-2", entry["region"])
	assert.Equal(t, "https://storage.example.test", entry["endpoint"])
	assert.Equal(t, true, entry["use_path_style"])
	assert.Equal(t, "when_required", entry["checksum_mode"])
}

// gcpStorageTestConfig supplies representative S3-compatible settings and credentials.
func gcpStorageTestConfig() *config.Config {
	cfg := config.DefaultConfig()

	cfg.Bucket = "test-bucket"
	cfg.Region = "ap-southeast-2"
	cfg.Endpoint = "https://storage.example.test"
	cfg.UsePathStyle = true
	cfg.AccessKeyID = "test-key"
	cfg.SecretAccessKey = "test-secret"

	return cfg
}
