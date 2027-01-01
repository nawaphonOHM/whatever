// This is the text that must appear at the top of source files.

package client

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestChooseTargetColl_ReturnsProbe verifies collection selection with empty and nonempty lists.
func TestChooseTargetColl_ReturnsProbe(t *testing.T) {
	assert.Equal(t, "probe", chooseTargetColl(nil))
	assert.Equal(t, "probe", chooseTargetColl(make([]string, 0)))
	assert.Equal(t, "users", chooseTargetColl([]string{"users"}))
}

// TestVerifyProbe_PropagatesFirestoreFlag_True verifies Firestore mode reaches the probe.
func TestVerifyProbe_PropagatesFirestoreFlag_True(t *testing.T) {
	rawClient, cleanup := createTestRawClient(t)
	defer cleanup()

	var capturedIsFirestore bool

	restoreProbe := SetMockProbe(func(ctx context.Context, c *Client, coll string) error {
		_ = ctx
		_ = coll
		capturedIsFirestore = c.IsFirestore()

		return nil
	})

	defer restoreProbe()

	err := verifyProbe(t.Context(), rawClient, testDefaultDB, true)
	require.NoError(t, err)
	assert.True(t, capturedIsFirestore)
}

// TestVerifyProbe_PropagatesFirestoreFlag_False verifies non-Firestore mode reaches the probe.
func TestVerifyProbe_PropagatesFirestoreFlag_False(t *testing.T) {
	rawClient, cleanup := createTestRawClient(t)
	defer cleanup()

	var capturedIsFirestore bool

	restoreProbe := SetMockProbe(func(ctx context.Context, c *Client, coll string) error {
		_ = ctx
		_ = coll
		capturedIsFirestore = c.IsFirestore()

		return nil
	})

	defer restoreProbe()

	err := verifyProbe(t.Context(), rawClient, testDefaultDB, false)
	require.NoError(t, err)
	assert.False(t, capturedIsFirestore)
}

// TestDefaultPingFirestoreClient_Disconnected verifies ping fails on a disconnected client.
func TestDefaultPingFirestoreClient_Disconnected(t *testing.T) {
	rawClient, _ := getDisconnectedDatabase(t)
	err := defaultPingFirestoreClient(t.Context(), rawClient, testDBName)
	assert.Error(t, err)
}

// TestProbeFirestoreCollections_Disconnected verifies collection listing fails after disconnect.
func TestProbeFirestoreCollections_Disconnected(t *testing.T) {
	_, db := getDisconnectedDatabase(t)
	colls, err := probeFirestoreCollections(t.Context(), db)
	assert.Nil(t, colls)
	assert.Error(t, err)
	assert.ErrorContains(t, err, "failed to list collections without maxTimeMS")
}

// TestDefaultProbeClient_FirestoreRouting verifies Firestore probing uses collection listing.
func TestDefaultProbeClient_FirestoreRouting(t *testing.T) {
	rawClient, _ := getDisconnectedDatabase(t)
	c := NewClient(rawClient, testDBName, true)
	err := defaultProbeClient(t.Context(), c, testDBName)
	require.Error(t, err)
	assert.ErrorContains(t, err, "failed to list collections without maxTimeMS")
}
