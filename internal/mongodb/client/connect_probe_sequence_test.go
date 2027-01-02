package client

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	errProbePrefix = "failed to probe mongodb"
	errStep2Substr = "failed to list collections without maxTimeMS"
	errStep3Substr = "failed to list collections with maxTimeMS"
	errStep4Substr = "failed to probe document in collection"
)

var (
	// ErrProbeSequenceStep2 simulates a collection-listing deadline.
	errProbeSequenceStep2 = errors.New(errStep2Substr + ": deadline")
	// ErrProbeSequenceStep3 simulates a timed collection-listing failure.
	errProbeSequenceStep3 = errors.New(errStep3Substr + ": server error")
	// ErrProbeSequenceStep4 simulates a document lookup failure.
	errProbeSequenceStep4 = errors.New(errStep4Substr + ` "users": err`)
)

// TestConnect_ProbeSequence_Step2_Failure verifies a collection listing error is reported.
func TestConnect_ProbeSequence_Step2_Failure(t *testing.T) {
	setupConnectPingEnv(t)

	exitCalled, cleanupExit := setupExitCapture()

	defer cleanupExit()

	cleanup := setupMockPingAndProbe(errProbeSequenceStep2)
	defer cleanup()

	client, err := Connect(t.Context())
	assert.Nil(t, client)
	assertProbeFailure(t, err, exitCalled, errStep2Substr)
}

// TestConnect_ProbeSequence_Step3_Failure verifies a timed collection listing error is reported.
func TestConnect_ProbeSequence_Step3_Failure(t *testing.T) {
	setupConnectPingEnv(t)

	exitCalled, cleanupExit := setupExitCapture()

	defer cleanupExit()

	cleanup := setupMockPingAndProbe(errProbeSequenceStep3)
	defer cleanup()

	client, err := Connect(t.Context())
	assert.Nil(t, client)
	assertProbeFailure(t, err, exitCalled, errStep3Substr)
}

// TestConnect_ProbeSequence_Step4_Failure verifies a document probe error is reported.
func TestConnect_ProbeSequence_Step4_Failure(t *testing.T) {
	setupConnectPingEnv(t)

	exitCalled, cleanupExit := setupExitCapture()

	defer cleanupExit()

	cleanup := setupMockPingAndProbe(errProbeSequenceStep4)
	defer cleanup()

	client, err := Connect(t.Context())
	assert.Nil(t, client)
	assertProbeFailure(t, err, exitCalled, errStep4Substr)
}

// TestConnect_ProbeSequence_Success verifies connection succeeds when the probe succeeds.
func TestConnect_ProbeSequence_Success(t *testing.T) {
	setupConnectPingEnv(t)

	cleanup := setupMockPingAndProbe(nil)

	defer cleanup()

	client, err := Connect(t.Context())
	require.NoError(t, err)
	require.NotNil(t, client)
	assert.NoError(t, client.Disconnect(t.Context()))
}

func assertProbeFailure(t *testing.T, err error, exitCalled *bool, substr string) {
	t.Helper()
	require.Error(t, err)
	assert.ErrorContains(t, err, errProbePrefix)
	assert.ErrorContains(t, err, substr)
	assert.True(t, *exitCalled)
}
