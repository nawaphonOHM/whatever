package mongodb

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/client"
)

func TestConnect_TLSFallback_ConnectionReset(t *testing.T) {
	runTestingFallbackTest(t, ErrTestTLSReset)
}

func TestConnect_TLSFallback_IncompleteRead(t *testing.T) {
	runTestingFallbackTest(t, ErrTestTLSIncompleteRead)
}

func TestConnect_TLSFallback_BrokenPipe(t *testing.T) {
	runTestingFallbackTest(t, ErrTestTLSWriteBrokenPipe)
}

func TestConnect_TLSFallback_ServerSelectionError(t *testing.T) {
	runTestingFallbackTest(t, ErrTestTLSServerSelectionTimeout)
}

func TestConnectURI_TLSFallback_ConnectionReset(t *testing.T) {
	attempts := 0
	setMockPingWithErr(t, &attempts, ErrTestTLSReadReset)

	ctx := context.Background()
	tc, err := ConnectURI(ctx, "mongodb://localhost:27017", WithTLS(false))
	require.NoError(t, err)
	require.NotNil(t, tc)
	assert.Equal(t, 2, attempts)
}

// setMockPingWithErr fails the first ping, then succeeds on retry.
func setMockPingWithErr(t *testing.T, attempts *int, initialErr error) {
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
			return initialErr
		}

		return nil
	}
	probeClient = func(context.Context, *client.Client, string) error {
		return nil
	}
}

// runTestingFallbackTest verifies that the initial error leads to a successful retry.
func runTestingFallbackTest(t *testing.T, initialErr error) {
	t.Helper()

	attempts := 0
	setMockPingWithErr(t, &attempts, initialErr)

	ctx := context.Background()
	tc, err := Connect(ctx, WithTLS(false))
	require.NoError(t, err)
	require.NotNil(t, tc)
	assert.Equal(t, 2, attempts)
}
