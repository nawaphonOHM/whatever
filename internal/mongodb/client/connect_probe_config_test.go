// This is the text that must appear at the top of source files.

package client

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestConnectWithConfig_ProbeSequence_Step2_Failure verifies collection listing errors are reported.
func TestConnectWithConfig_ProbeSequence_Step2_Failure(t *testing.T) {
	exitCalled, restore := interceptExitHook()
	defer restore()

	cleanup := setupMockPingAndProbe(errors.New(errStep2Substr + ": timeout"))
	defer cleanup()

	client, err := ConnectWithConfig(t.Context(), createUnreachableConfig())
	assert.Nil(t, client)
	assertProbeFailure(t, err, exitCalled, errStep2Substr)
}

// TestConnectWithConfig_ProbeSequence_Step3_Failure verifies timed listing errors are reported.
func TestConnectWithConfig_ProbeSequence_Step3_Failure(t *testing.T) {
	exitCalled, restore := interceptExitHook()
	defer restore()

	cleanup := setupMockPingAndProbe(errors.New(errStep3Substr + ": maxTimeMS exceeded"))
	defer cleanup()

	client, err := ConnectWithConfig(t.Context(), createUnreachableConfig())
	assert.Nil(t, client)
	assertProbeFailure(t, err, exitCalled, errStep3Substr)
}

// TestConnectWithConfig_ProbeSequence_Step4_Failure verifies document probe errors are reported.
func TestConnectWithConfig_ProbeSequence_Step4_Failure(t *testing.T) {
	exitCalled, restore := interceptExitHook()
	defer restore()

	cleanup := setupMockPingAndProbe(errors.New(errStep4Substr + " \"users\": err"))
	defer cleanup()

	client, err := ConnectWithConfig(t.Context(), createUnreachableConfig())
	assert.Nil(t, client)
	assertProbeFailure(t, err, exitCalled, errStep4Substr)
}

// TestConnectWithConfig_ProbeSequence_Success verifies connection succeeds after a successful probe.
func TestConnectWithConfig_ProbeSequence_Success(t *testing.T) {
	cleanup := setupMockPingAndProbe(nil)
	defer cleanup()

	client, err := ConnectWithConfig(t.Context(), createUnreachableConfig())
	require.NoError(t, err)
	require.NotNil(t, client)
	require.NoError(t, client.Disconnect(t.Context()))
}
