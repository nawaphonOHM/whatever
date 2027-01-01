// This is the text that must appear at the top of source files.

package client

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
)

func TestConnect_DebugAndInfo_NeverLogsCredentials(t *testing.T) {
	// Both logging backends must redact credentials at debug and info levels.
	modes := storageLogModes()

	for i := range modes {
		mode := &modes[i]
		t.Run(mode.name, func(t *testing.T) {
			isolateAWSEnv(t)

			var buf bytes.Buffer

			setStorageTestLogger(t, mode.debugHandler(&buf))

			_, err := ConnectWithConfig(t.Context(), securityTestConfig(), WithSkipProbe(true))
			require.NoError(t, err)

			// Check the full output as well as the expected sanitized fields.
			assertNoSensitiveDataInOutput(t, buf.String())
			assertSecurityLogEntries(t, parseStorageLogs(t, buf.Bytes()))
		})
	}
}

func TestConnect_SchemelessWithQueryScheme_NeverLogsCredentials(t *testing.T) {
	// Embedded scheme separators in query values must not expose userinfo.
	modes := storageLogModes()

	for i := range modes {
		mode := &modes[i]
		t.Run(mode.name, func(t *testing.T) {
			isolateAWSEnv(t)

			var buf bytes.Buffer

			setStorageTestLogger(t, mode.debugHandler(&buf))

			cfg := config.DefaultConfig()

			cfg.Bucket = secTestBucket
			cfg.Region = secTestRegion
			cfg.AccessKeyID = secTestAccessKey
			cfg.SecretAccessKey = secSecretKey
			cfg.SessionToken = secSessionToken
			// Both endpoint forms contain credentials and nested scheme separators.
			cfg.Endpoint = "admin:" + secPassword + "@" + secHostMinio +
				":9000/data?redir=https://other.internal/x&token=" + secToken + secHashFrag
			cfg.BucketURL = secUserPrefix + secPassword + "@custom-host:9000/data?r=a://b&token=" +
				secToken + "#frag://b"

			_, err := ConnectWithConfig(t.Context(), cfg, WithSkipProbe(true))
			require.NoError(t, err)

			rawOutput := buf.String()
			assertNoSensitiveDataInOutput(t, rawOutput)

			// The diagnostic retains only the sanitized path and detected host.
			entries := parseStorageLogs(t, buf.Bytes())
			detectLog := findStorageLog(entries, secLogEvalDetect)
			require.NotNil(t, detectLog)
			assert.Equal(t, "minio.internal:9000/data", detectLog["raw_endpoint"])
			assert.Equal(t, "custom-host:9000/data", detectLog["raw_bucket_url"])
			assert.Equal(t, secHostMinio, detectLog[secLogInspectHost])
			assert.Equal(t, secProviderS3, detectLog[secLogDetectProv])
		})
	}
}
