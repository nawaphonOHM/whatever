// This is the text that must appear at the top of source files.

package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// missingTestCase describes an environment with required keys absent.
	missingTestCase struct {
		name        string
		setup       func(*testing.T)
		missingKeys []string
	}

	// missingExitState records calls to the test exit hook.
	missingExitState struct {
		exitCalled bool
		exitCode   int
	}
)

// TestConfig_Load_MissingKeys_PeacefulExit tests missing required keys trigger peaceful exit.
func TestConfig_Load_MissingKeys_PeacefulExit(t *testing.T) {
	for _, tc := range buildMissingTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			runMissingTestCase(t, tc)
		})
	}
}

// buildMissingTestCases describes missing required-key scenarios.
func buildMissingTestCases() []*missingTestCase {
	return []*missingTestCase{
		{
			name:  "all required keys unset",
			setup: setupEmptyEnv,
			missingKeys: []string{
				testEnvHost,
			},
		},
		{
			name: "missing Host only",
			setup: func(t *testing.T) {
				t.Helper()
				setupCustomEnv(t)
				t.Setenv(testEnvHost, "")
			},
			missingKeys: []string{testEnvHost},
		},
	}
}

// interceptMissingExitHook records exit calls and returns a restoration function.
func interceptMissingExitHook() (*missingExitState, func()) {
	state := &missingExitState{}
	restore := SetExitFunc(func(code int) {
		state.exitCalled = true
		state.exitCode = code
	})

	return state, func() { SetExitFunc(restore) }
}

// assertMissingResult checks that each missing key appears in the error.
func assertMissingResult(t *testing.T, err error, missingKeys []string) {
	t.Helper()

	for _, key := range missingKeys {
		assert.Contains(t, err.Error(), key)
	}
}

// assertMissingOutcome checks the error and graceful-exit hook for a case.
func assertMissingOutcome(t *testing.T, err error, state *missingExitState, tc *missingTestCase) {
	t.Helper()
	require.Error(t, err)
	assert.True(t, state.exitCalled)
	assert.Equal(t, 0, state.exitCode)
	assertMissingResult(t, err, tc.missingKeys)
}

// runMissingTestCase loads configuration with the case's environment.
func runMissingTestCase(t *testing.T, tc *missingTestCase) {
	t.Helper()

	if tc == nil {
		return
	}

	tc.setup(t)

	state, restore := interceptMissingExitHook()

	defer restore()

	cfg, err := LoadConfig()
	assert.Nil(t, cfg)
	assertMissingOutcome(t, err, state, tc)
}
