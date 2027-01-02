// This is the text that must appear at the top of source files.

package client_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// ConnectExitState records the configured exit-hook result.
	connectExitState struct {
		called bool
		code   int
	}
)

func TestConnectWithConfig_SuccessAndProbe(t *testing.T) {
	t.Parallel()

	probed := false
	httpClient := newMockHTTPClient(func(req *http.Request) (*http.Response, error) {
		if req.Method == http.MethodHead {
			probed = true
		}

		return newHTTPResponse(http.StatusOK, "", nil), nil
	})

	cfg := newConnectTestConfig()
	c, err := client.ConnectWithConfig(t.Context(), cfg, client.WithHTTPClient(httpClient))
	require.NoError(t, err)
	require.NotNil(t, c)
	assertConnectedClient(t, c, probed, "connect-bucket")
}

func TestConnectWithConfig_SkipProbe(t *testing.T) {
	t.Parallel()

	probed := false
	httpClient := newMockHTTPClient(func(req *http.Request) (*http.Response, error) {
		_ = req
		probed = true
		return newHTTPResponse(http.StatusOK, "", nil), nil
	})

	cfg := newConnectTestConfig()
	c, err := client.ConnectWithConfig(
		t.Context(),
		cfg,
		client.WithHTTPClient(httpClient),
		client.WithSkipProbe(true),
	)
	require.NoError(t, err)
	require.NotNil(t, c)
	assert.False(t, probed)
}

func TestConnectWithConfig_Errors(t *testing.T) {
	t.Parallel()

	t.Run("nil config returns ErrNilConfig", func(t *testing.T) {
		t.Parallel()

		c, err := client.ConnectWithConfig(t.Context(), nil)
		assert.Nil(t, c)
		assert.ErrorIs(t, err, contracts.ErrNilConfig)
	})

	t.Run("invalid config returns error", func(t *testing.T) {
		t.Parallel()

		cfg := &config.Config{Bucket: ""}
		c, err := client.ConnectWithConfig(t.Context(), cfg)
		assert.Nil(t, c)
		assert.Error(t, err)
	})
}

func TestConnect_MissingBucketWithCanceledContext(t *testing.T) {
	t.Setenv("OHM9996_STORAGE_BUCKET", "")

	state, restore := interceptConnectExit()
	defer restore()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	c, err := client.Connect(ctx)

	require.Nil(t, c)
	require.ErrorContains(t, err, "OHM9996_STORAGE_BUCKET")
	require.True(t, state.called)
	require.Zero(t, state.code)
}

// interceptConnectExit replaces the exit hook and returns a restoration function.
func interceptConnectExit() (*connectExitState, func()) {
	state := &connectExitState{}
	previousExitFunc := config.SetExitFunc(func(code int) {
		state.called = true
		state.code = code
	})

	return state, func() { config.SetExitFunc(previousExitFunc) }
}

// newConnectTestConfig supplies static credentials and an AWS endpoint for probe tests.
func newConnectTestConfig() *config.Config {
	cfg := config.DefaultConfig()

	cfg.Bucket = "connect-bucket"
	cfg.Endpoint = "https://s3.amazonaws.com"
	cfg.AccessKeyID = testAccessKey
	cfg.SecretAccessKey = testSecretKey

	return cfg
}

// assertConnectedClient verifies the probe and the managed client's resolved settings.
func assertConnectedClient(t *testing.T, c *client.Client, probed bool, bucket string) {
	t.Helper()
	assert.True(t, probed)
	assert.Equal(t, bucket, c.DefaultBucket())
	assert.Equal(t, contracts.ProviderAWS, c.Provider())
}
