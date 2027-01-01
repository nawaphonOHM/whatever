// This is the text that must appear at the top of source files.

package mongodb

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/client"
)

const (
	// The testInvalidPort is outside the valid TCP port range.
	testInvalidPort = 99999
)

func TestConnect_InvalidPort(t *testing.T) {
	ctx := context.Background()
	tc, err := Connect(ctx, WithPort(testInvalidPort))
	require.ErrorIs(t, err, ErrInvalidPort)
	assert.Nil(t, tc)
}

func TestConnect_ProbeFailure(t *testing.T) {
	expectedErr := errors.New("simulated probe error")
	setMockProbeError(t, expectedErr)

	ctx := context.Background()
	tc, err := Connect(ctx, WithDatabase("probe_test_db"))
	require.Error(t, err)
	assert.Nil(t, tc)
	assert.Contains(t, err.Error(), "simulated probe error")
}

func TestConnect_PingFailure(t *testing.T) {
	expectedErr := errors.New("simulated ping error")
	setMockPingError(t, expectedErr)

	ctx := context.Background()
	tc, err := Connect(ctx)
	require.Error(t, err)
	assert.Nil(t, tc)
	assert.Contains(t, err.Error(), "simulated ping error")
}

func TestConnect_PingSuccess(t *testing.T) {
	pingCalled := false
	setMockPingSuccess(t, &pingCalled)

	ctx := context.Background()
	tc, err := Connect(ctx, WithDatabase("ping_db"))
	require.NoError(t, err)
	require.NotNil(t, tc)
	assert.True(t, pingCalled)
	assert.Equal(t, "ping_db", tc.Database().Name())
}

// setMockPingError replaces ping with a failure and restores it after the test.
func setMockPingError(t *testing.T, expectedErr error) {
	t.Helper()

	origPing := pingClient
	t.Cleanup(func() { pingClient = origPing })

	pingClient = func(context.Context, *mongo.Client) error {
		return expectedErr
	}
}

// setMockPingSuccess installs successful ping and probe mocks for the test.
func setMockPingSuccess(t *testing.T, pingCalled *bool) {
	t.Helper()

	origPing := pingClient
	origProbe := probeClient
	t.Cleanup(func() {
		pingClient = origPing
		probeClient = origProbe
	})

	pingClient = func(context.Context, *mongo.Client) error {
		if pingCalled != nil {
			*pingCalled = true
		}

		return nil
	}
	probeClient = func(context.Context, *client.Client, string) error {
		return nil
	}
}

// setMockProbeError installs a successful ping and a failing probe for the test.
func setMockProbeError(t *testing.T, expectedErr error) {
	t.Helper()

	origPing := pingClient
	origProbe := probeClient
	t.Cleanup(func() {
		pingClient = origPing
		probeClient = origProbe
	})

	pingClient = func(context.Context, *mongo.Client) error {
		return nil
	}
	probeClient = func(context.Context, *client.Client, string) error {
		return expectedErr
	}
}
