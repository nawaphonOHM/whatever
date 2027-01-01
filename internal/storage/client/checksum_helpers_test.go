// This is the text that must appear at the top of source files.

package client_test

import (
	"net/http"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
)

// assertWhenRequiredChecksum checks that checksum handling is required-only.
func assertWhenRequiredChecksum(t *testing.T, opts s3.Options) {
	t.Helper()
	assert.Equal(t, aws.RequestChecksumCalculationWhenRequired, opts.RequestChecksumCalculation)
	assert.Equal(t, aws.ResponseChecksumValidationWhenRequired, opts.ResponseChecksumValidation)
	assert.True(t, opts.DisableLogOutputChecksumValidationSkipped)
}

// assertWhenSupportedChecksum checks that checksum handling is enabled when supported.
func assertWhenSupportedChecksum(t *testing.T, opts s3.Options) {
	t.Helper()
	assert.Equal(t, aws.RequestChecksumCalculationWhenSupported, opts.RequestChecksumCalculation)
	assert.Equal(t, aws.ResponseChecksumValidationWhenSupported, opts.ResponseChecksumValidation)
	assert.True(t, opts.DisableLogOutputChecksumValidationSkipped)
}

// connectForChecksum constructs a client without a network probe for option checks.
func connectForChecksum(t *testing.T, cfg *config.Config) *client.Client {
	t.Helper()

	httpClient := newMockHTTPClient(func(*http.Request) (*http.Response, error) {
		return newHTTPResponse(http.StatusOK, "", nil), nil
	})
	c, err := client.ConnectWithConfig(
		t.Context(),
		cfg,
		client.WithHTTPClient(httpClient),
		client.WithSkipProbe(true),
	)
	require.NoError(t, err)

	return c
}

// assertConnectChecksumWhenRequired checks the effective options after connecting.
func assertConnectChecksumWhenRequired(t *testing.T, cfg *config.Config) {
	t.Helper()

	c := connectForChecksum(t, cfg)
	assertWhenRequiredChecksum(t, c.RawClient().Options())
}

// setOpposingChecksumEnv configures SDK defaults opposite to the required-only mode.
func setOpposingChecksumEnv(t *testing.T) {
	t.Helper()
	isolateAWSEnv(t)
	t.Setenv("AWS_REQUEST_CHECKSUM_CALCULATION", "WHEN_SUPPORTED")
	t.Setenv("AWS_RESPONSE_CHECKSUM_VALIDATION", "WHEN_SUPPORTED")
	t.Setenv("AWS_ACCESS_KEY_ID", testAccessKey)
	t.Setenv("AWS_SECRET_ACCESS_KEY", testSecretKey)
}
