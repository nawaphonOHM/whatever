package client

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	// ErrCustomMockProbe simulates a custom probe error.
	errCustomMockProbe = errors.New("custom mock probe error")
	// ErrTemporaryMockProbe simulates a temporary probe error.
	errTemporaryMockProbe = errors.New("temporary error")
)

// TestSetMockProbe_OverridesAndRestores verifies replacing and restoring the probe.
func TestSetMockProbe_OverridesAndRestores(t *testing.T) {
	restore := SetMockProbe(func(context.Context, *Client, string) error {
		return errCustomMockProbe
	})

	defer restore()

	assert.Equal(t, errCustomMockProbe, probeClient(t.Context(), nil, "testdb"))

	restore()
	assert.Equal(t, ErrNilClient, probeClient(t.Context(), nil, "testdb"))
}

// TestSetMockProbe_NilRestoresDefault verifies nil selects the default probe.
func TestSetMockProbe_NilRestoresDefault(t *testing.T) {
	restore := SetMockProbe(func(context.Context, *Client, string) error {
		return errTemporaryMockProbe
	})
	defer restore()

	SetMockProbe(nil)
	assert.Equal(t, ErrNilClient, probeClient(t.Context(), nil, "testdb"))
}

func setupMockPingAndProbe(probeErr error) func() {
	cleanupPing := SetMockPing(func(context.Context, *mongo.Client) error {
		return nil
	})
	cleanupProbe := SetMockProbe(func(context.Context, *Client, string) error {
		return probeErr
	})

	return func() {
		cleanupProbe()
		cleanupPing()
	}
}
