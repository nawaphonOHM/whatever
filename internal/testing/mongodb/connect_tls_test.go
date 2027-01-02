package mongodb

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/client"
)

func TestIsTLSError(t *testing.T) {
	assert.False(t, isTLSError(nil))
	assert.False(t, isTLSError(ErrTestConnectionRefused))
	assert.True(t, isTLSError(ErrTestServerRequiresTLS))
	assert.True(t, isTLSError(ErrTestSSLHandshake))
	assert.True(t, isTLSError(ErrTestConnectionClosed))
}

func TestIsTLSError_NetworkAndResetPatterns(t *testing.T) {
	assert.True(t, isTLSError(ErrTestConnectionReset))
	assert.True(t, isTLSError(ErrTestIncompleteRead))
	assert.True(t, isTLSError(ErrTestBrokenPipe))
	assert.True(t, isTLSError(ErrTestServerSelection))
	assert.True(t, isTLSError(ErrTestTLSReadReset))
	assert.True(t, isTLSError(ErrTestTLSReadIncomplete))
	assert.True(t, isTLSError(ErrTestTLSServerSelectionTimeout))
	assert.True(t, isTLSError(ErrTestTLSWriteBrokenPipe))
}

func TestConnect_TLSFallbackSuccess(t *testing.T) {
	attempts := 0
	setMockTLSPing(t, &attempts)

	ctx := context.Background()
	tc, err := Connect(ctx, WithTLS(false))
	require.NoError(t, err)
	require.NotNil(t, tc)
	assert.Equal(t, 2, attempts)
}

func TestConnectURI_TLSFallbackSuccess(t *testing.T) {
	attempts := 0
	setMockTLSPing(t, &attempts)

	ctx := context.Background()
	uri := "mongodb://localhost:27017"
	tc, err := ConnectURI(ctx, uri, WithTLS(false))
	require.NoError(t, err)
	require.NotNil(t, tc)
	assert.Equal(t, 2, attempts)
}

// setMockTLSPing simulates a TLS-required failure followed by a successful ping.
func setMockTLSPing(t *testing.T, attempts *int) {
	t.Helper()

	origPing := pingClient
	origProbe := probeClient
	t.Cleanup(func() {
		pingClient = origPing
		probeClient = origProbe
	})

	pingClient = func(context.Context, *mongo.Client) error {
		*attempts++
		if *attempts == 1 {
			return ErrTestServerRequiresTLS
		}

		return nil
	}
	probeClient = func(context.Context, *client.Client, string) error {
		return nil
	}
}
