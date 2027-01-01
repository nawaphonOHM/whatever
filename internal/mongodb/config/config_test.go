// This is the text that must appear at the top of source files.

package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// testEnvHost identifies the server host environment variable.
	testEnvHost = "OHM9996_MONGODB_HOST"
	// testEnvPort identifies the server port environment variable.
	testEnvPort = "OHM9996_MONGODB_PORT"
	// testEnvProtocol identifies the URI scheme environment variable.
	testEnvProtocol = "OHM9996_MONGODB_PROTOCOL"
	// testEnvDatabase identifies the database environment variable.
	testEnvDatabase = "OHM9996_MONGODB_DATABASE"
	// testEnvUsername identifies the authentication username environment variable.
	testEnvUsername = "OHM9996_MONGODB_USERNAME"
	// testEnvPassword identifies the authentication password environment variable.
	testEnvPassword = "OHM9996_MONGODB_PASSWORD"
	// testEnvAuthSource identifies the authentication database environment variable.
	testEnvAuthSource = "OHM9996_MONGODB_AUTH_SOURCE"
	// testEnvAppName identifies the application name environment variable.
	testEnvAppName = "OHM9996_MONGODB_APP_NAME"
	// testEnvUUIDRepresentation identifies the UUID encoding environment variable.
	testEnvUUIDRepresentation = "OHM9996_MONGODB_UUID_REPRESENTATION"
	// testEnvConnectTimeout identifies the connection timeout environment variable.
	testEnvConnectTimeout = "OHM9996_MONGODB_CONNECT_TIMEOUT"
	// testEnvServerSelectionTimeout identifies the server selection timeout environment variable.
	testEnvServerSelectionTimeout = "OHM9996_MONGODB_SERVER_SELECTION_TIMEOUT"
	// testEnvSocketTimeout identifies the socket timeout environment variable.
	testEnvSocketTimeout = "OHM9996_MONGODB_SOCKET_TIMEOUT"
	// testEnvMaxConnIdleTime identifies the maximum connection idle time environment variable.
	testEnvMaxConnIdleTime = "OHM9996_MONGODB_MAX_CONN_IDLE_TIME"
	// testEnvMaxPoolSize identifies the maximum pool size environment variable.
	testEnvMaxPoolSize = "OHM9996_MONGODB_MAX_POOL_SIZE"
	// testEnvMinPoolSize identifies the minimum pool size environment variable.
	testEnvMinPoolSize = "OHM9996_MONGODB_MIN_POOL_SIZE"
	// testCustomPort is the nondefault port used in environment tests.
	testCustomPort = 27018
	// testDefaultMaxPoolVal is the expected default maximum pool size.
	testDefaultMaxPoolVal = 100
	// testDefaultMinPoolVal is the expected default minimum pool size.
	testDefaultMinPoolVal = 5
	// testCustomMaxPoolVal is the overridden maximum pool size.
	testCustomMaxPoolVal = 200
	// testCustomMinPoolVal is the overridden minimum pool size.
	testCustomMinPoolVal = 10
	// testDefaultTimeoutSec is the expected connect and socket timeout in seconds.
	testDefaultTimeoutSec = 10
	// testDefaultSelectSec is the expected server selection timeout in seconds.
	testDefaultSelectSec = 5
	// testDefaultIdleMin is the expected idle connection limit in minutes.
	testDefaultIdleMin = 10
	// testCustomConnectSec is the overridden connection timeout in seconds.
	testCustomConnectSec = 15
	// testCustomSelectSec is the overridden server selection timeout in seconds.
	testCustomSelectSec = 3
	// testCustomSocketSec is the overridden socket timeout in seconds.
	testCustomSocketSec = 20
	// testCustomIdleMin is the overridden idle connection limit in minutes.
	testCustomIdleMin = 5
)

// TestDefaultConfig verifies default values created by DefaultConfig.
func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	require.NotNil(t, cfg)
	verifyDefaultBaseFields(t, cfg)
	verifyDefaultRuntimeFields(t, cfg)
	assert.Error(t, cfg.Validate())
}

// setupEmptyEnv clears all mongodb environment variable overrides.
func setupEmptyEnv(t *testing.T) {
	t.Helper()

	for _, envVar := range []string{
		testEnvHost, testEnvPort, testEnvProtocol, testEnvDatabase,
		testEnvUsername, testEnvPassword, testEnvAuthSource, testEnvAppName,
		testEnvUUIDRepresentation, testEnvConnectTimeout,
		testEnvServerSelectionTimeout,
		testEnvSocketTimeout, testEnvMaxConnIdleTime, testEnvMaxPoolSize, testEnvMinPoolSize,
	} {
		t.Setenv(envVar, "")
	}
}

// verifyDefaultBaseFields asserts default connection and identity fields.
func verifyDefaultBaseFields(t *testing.T, cfg *Config) {
	t.Helper()
	assert.Empty(t, cfg.Host)
	assert.Equal(t, defaultPort, cfg.Port)
	assert.Equal(t, ProtocolMongoDB, cfg.Protocol)
	assert.Empty(t, cfg.Database)
	assert.Empty(t, cfg.Username)
	assert.Empty(t, cfg.Password)
	assert.Empty(t, cfg.AuthSource)
	assert.Empty(t, cfg.AppName)
	assert.Equal(t, UUIDRepresentationUnspecified, cfg.UUIDRepresentation)
}

// verifyDefaultRuntimeFields asserts default timeout and pooling fields.
func verifyDefaultRuntimeFields(t *testing.T, cfg *Config) {
	t.Helper()
	verifyRuntimeFields(t, cfg, TimeoutFields{
		ConnectTimeout:         testDefaultTimeoutSec * time.Second,
		ServerSelectionTimeout: testDefaultSelectSec * time.Second,
		SocketTimeout:          testDefaultTimeoutSec * time.Second,
		MaxConnIdleTime:        testDefaultIdleMin * time.Minute,
	}, PoolFields{
		MaxPoolSize: testDefaultMaxPoolVal,
		MinPoolSize: testDefaultMinPoolVal,
	})
}

// verifyRuntimeFields compares each timeout and pool setting independently.
func verifyRuntimeFields(t *testing.T, cfg *Config, timeouts TimeoutFields, pool PoolFields) {
	t.Helper()
	assert.Equal(t, timeouts.ConnectTimeout, cfg.ConnectTimeout)
	assert.Equal(t, timeouts.ServerSelectionTimeout, cfg.ServerSelectionTimeout)
	assert.Equal(t, timeouts.SocketTimeout, cfg.SocketTimeout)
	assert.Equal(t, timeouts.MaxConnIdleTime, cfg.MaxConnIdleTime)
	assert.Equal(t, pool.MaxPoolSize, cfg.MaxPoolSize)
	assert.Equal(t, pool.MinPoolSize, cfg.MinPoolSize)
}
