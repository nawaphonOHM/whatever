// This is the text that must appear at the top of source files.

package config

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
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

	// Missing context key used in missing-config tests.
	missingContextKey struct{}

	// Captures the context passed to the graceful log.
	missingContextHandler struct {
		value any
		err   error
		msg   string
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

func TestConfig_Load_MissingKeys_Context(t *testing.T) {
	setupEmptyEnv(t)

	handler, exitCode := setupMissingContextWorker(t)

	ctx, cancel := context.WithCancel(context.WithValue(t.Context(), missingContextKey{}, "request-id"))
	cancel()

	cfg, err := LoadConfigContext(ctx)
	handler.assertMissingContextOutcome(t, cfg, err, *exitCode)
}

// setupMissingContextWorker installs a synchronous worker that captures log context.
func setupMissingContextWorker(t *testing.T) (*missingContextHandler, *int) {
	t.Helper()

	handler := &missingContextHandler{}

	var exitCode int

	previousWorker := central.DefaultWorker()

	central.SetDefaultWorker(central.New(slog.New(handler), 0, func(code int) { exitCode = code }))
	t.Cleanup(func() { central.SetDefaultWorker(previousWorker) })

	return handler, &exitCode
}

// assertMissingContextOutcome checks the detached graceful log context and exit result.
func (mc *missingContextHandler) assertMissingContextOutcome(t *testing.T, cfg *Config, err error, exitCode int) {
	t.Helper()

	assert.Nil(t, cfg)
	require.Error(t, err)
	assert.ErrorIs(t, err, errMissingRequiredKeys)
	assert.Contains(t, err.Error(), testEnvHost)
	assert.Equal(t, 0, exitCode)
	assert.Equal(t, "request-id", mc.value)
	require.NoError(t, mc.err)
	assert.Contains(t, mc.msg, "missing required mongodb configuration keys")
}

// Enabled reports that the context-capturing test handler accepts every log record.
func (mc *missingContextHandler) Enabled(context.Context, slog.Level) bool {
	return mc != nil
}

func (mc *missingContextHandler) Handle(ctx context.Context, record slog.Record) error {
	mc.value = ctx.Value(missingContextKey{})
	mc.err = ctx.Err()
	mc.msg = record.Message

	return nil
}

// WithAttrs preserves the context-capturing test handler.
func (mc *missingContextHandler) WithAttrs([]slog.Attr) slog.Handler {
	return mc
}

// WithGroup preserves the context-capturing test handler.
func (mc *missingContextHandler) WithGroup(string) slog.Handler {
	return mc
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
