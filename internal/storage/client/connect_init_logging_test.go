// This is the text that must appear at the top of source files.

package client

import (
	"bytes"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

const (
	// testLogBucket identifies the bucket in lifecycle records.
	testLogBucket = "test-bucket"
	// testLogRegion identifies the effective region in lifecycle records.
	testLogRegion = "ap-southeast-2"
	// testLogEndpoint identifies the effective endpoint in lifecycle records.
	testLogEndpoint = "https://storage.example.test"
)

func TestStorageInitializationAndCompletionLogs_JSONAndGCP(t *testing.T) {
	modes := storageLogModes()
	for i := range modes {
		mode := modes[i]
		t.Run(mode.name, func(t *testing.T) {
			assertStorageLifecycleLogs(t, mode)
		})
	}
}

// testLifecycleAWSParams supplies representative settings for lifecycle records.
func testLifecycleAWSParams() lifecycleLogParams {
	return lifecycleLogParams{
		provider: contracts.ProviderAWS,
		bucket:   testLogBucket,
		s3Opts: s3.Options{
			Region:       testLogRegion,
			BaseEndpoint: aws.String(testLogEndpoint),
			UsePathStyle: true,
		},
	}
}

// assertStorageLifecycleLogs checks both lifecycle records for a logging format.
func assertStorageLifecycleLogs(t *testing.T, mode storageLogMode) {
	t.Helper()
	isolateAWSEnv(t)

	var output bytes.Buffer

	setStorageTestLogger(t, mode.handler(&output))

	p := testLifecycleAWSParams()
	logInitialization(t.Context(), &p)
	logStartupComplete(t.Context(), &p)

	entries := parseStorageLogs(t, output.Bytes())
	assertStorageInitializationEntry(t, findStorageLog(entries, "initializing storage client"), mode)
	assertStorageCompletionEntry(t, findStorageLog(entries, "storage client initialization complete"), mode)
}

// assertStorageInitializationEntry verifies the severity and effective client settings.
func assertStorageInitializationEntry(t *testing.T, entry map[string]any, mode storageLogMode) {
	t.Helper()
	require.NotNil(t, entry)
	assert.Equal(t, "INFO", entry[mode.levelKey])
	assert.Equal(t, "aws", entry["provider"])
	assert.Equal(t, testLogBucket, entry["bucket"])
	assert.Equal(t, testLogRegion, entry["region"])
	assert.Equal(t, testLogEndpoint, entry["endpoint"])

	usePathStyle, ok := entry["use_path_style"].(bool)
	require.True(t, ok)
	assert.True(t, usePathStyle)
	assert.Equal(t, "when_supported", entry["checksum_mode"])
}

// assertStorageCompletionEntry checks that completion includes the same settings.
func assertStorageCompletionEntry(t *testing.T, entry map[string]any, mode storageLogMode) {
	t.Helper()
	assertStorageInitializationEntry(t, entry, mode)
}
