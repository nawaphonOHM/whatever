package client

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/config"
)

const (
	testUnreachUser = "unreach_user"
	testUnreachPass = "unreach_pass"
	testUnreachPort = 59999
)

var (
	// ErrSimulatedProbeFailure simulates a failed MongoDB probe.
	errSimulatedProbeFailure = errors.New("simulated probe failure")
)

// TestConnectWithConfig_NilConfig verifies nil configuration is rejected.
func TestConnectWithConfig_NilConfig(t *testing.T) {
	ctx := t.Context()
	client, err := ConnectWithConfig(ctx, nil)
	assert.ErrorIs(t, err, config.ErrNilConfig)
	assert.Nil(t, client)
}

// TestConnectWithConfig_InvalidConfig verifies invalid configuration is rejected.
func TestConnectWithConfig_InvalidConfig(t *testing.T) {
	ctx := t.Context()
	invalidCfg := &config.Config{Host: ""}
	client, err := ConnectWithConfig(ctx, invalidCfg)
	require.Error(t, err)
	assert.ErrorContains(t, err, "invalid mongodb config")
	assert.Nil(t, client)
}

// TestConnectWithConfig_PingFailure verifies ping failure invokes the exit hook.
func TestConnectWithConfig_PingFailure(t *testing.T) {
	exitCalled, restore := interceptExitHook()
	defer restore()

	ctx, cancel := context.WithTimeout(t.Context(), testContextDur)
	defer cancel()

	client, err := ConnectWithConfig(ctx, createUnreachableConfig())
	require.Error(t, err)
	assert.ErrorContains(t, err, "failed to ping mongodb")
	assert.Nil(t, client)
	assert.True(t, *exitCalled)
}

// TestConnectWithConfig_WithOptions verifies connection errors with extra driver options.
func TestConnectWithConfig_WithOptions(t *testing.T) {
	exitCalled, restore := interceptExitHook()
	defer restore()

	extraOpt := options.Client().SetAppName("custom-connect-app")
	ctx, cancel := context.WithTimeout(t.Context(), testContextDur)

	defer cancel()

	client, err := ConnectWithConfig(ctx, createUnreachableConfig(), WithDriverOptions(extraOpt))
	require.Error(t, err)
	assert.ErrorContains(t, err, "failed to ping mongodb")
	assert.Nil(t, client)
	assert.True(t, *exitCalled)
}

// TestConnectWithConfig_ProbeFailure verifies a probe error invokes the exit hook.
func TestConnectWithConfig_ProbeFailure(t *testing.T) {
	exitCalled, restore := interceptExitHook()
	defer restore()

	cleanup := setupMockPingAndProbe(errSimulatedProbeFailure)
	defer cleanup()

	client, err := ConnectWithConfig(t.Context(), createUnreachableConfig())
	require.Error(t, err)
	assert.ErrorContains(t, err, "failed to probe mongodb")
	assert.Nil(t, client)
	assert.True(t, *exitCalled)
}

func createUnreachableConfig() *config.Config {
	cfg := config.DefaultConfig()

	cfg.Host = "127.0.0.1"
	cfg.Port = testUnreachPort
	cfg.Username = testUnreachUser
	cfg.Password = testUnreachPass
	cfg.Protocol = config.ProtocolMongoDB
	cfg.UUIDRepresentation = config.UUIDRepresentationUnspecified

	return cfg
}

func interceptExitHook() (*bool, func()) {
	var exitCalled bool

	restore := SetExitFunc(func(int) {
		exitCalled = true
	})

	return &exitCalled, func() { SetExitFunc(restore) }
}
