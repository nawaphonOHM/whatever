package client

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	// ErrTLSConnectionReset simulates a dropped TCP connection.
	errTLSConnectionReset = errors.New("read tcp 127.0.0.1:59999: read: connection reset by peer")
	// ErrTLSIncompleteRead simulates an incomplete network read.
	errTLSIncompleteRead = errors.New("incomplete read of full message: connection reset by peer")
	// ErrTLSBrokenPipe simulates a broken TCP pipe.
	errTLSBrokenPipe = errors.New("write: broken pipe")
	// ErrTLSServerSelection simulates a server-selection timeout.
	errTLSServerSelection = errors.New("server selection error: context deadline exceeded")
)

// TestConnect_TLSFallback_ConnectionReset verifies TLS retry after a connection reset.
func TestConnect_TLSFallback_ConnectionReset(t *testing.T) {
	runFallbackResetTest(t, errTLSConnectionReset)
}

// TestConnect_TLSFallback_IncompleteRead verifies TLS retry after an incomplete read.
func TestConnect_TLSFallback_IncompleteRead(t *testing.T) {
	runFallbackResetTest(t, errTLSIncompleteRead)
}

// TestConnect_TLSFallback_BrokenPipe verifies TLS retry after a broken pipe.
func TestConnect_TLSFallback_BrokenPipe(t *testing.T) {
	runFallbackResetTest(t, errTLSBrokenPipe)
}

// TestConnect_TLSFallback_ServerSelectionError verifies TLS retry after server selection failure.
func TestConnect_TLSFallback_ServerSelectionError(t *testing.T) {
	runFallbackResetTest(t, errTLSServerSelection)
}

func runFallbackResetTest(t *testing.T, initialErr error) {
	t.Helper()

	var attempts int

	cleanup := setupMockPing(func(context.Context, *mongo.Client) error {
		attempts++
		if attempts == 1 {
			return initialErr
		}

		return nil
	})

	defer cleanup()

	client, err := ConnectWithConfig(t.Context(), createValidTestConfig())
	require.NoError(t, err)
	require.NotNil(t, client)
	assert.Equal(t, 2, attempts)
}
