// This is the text that must appear at the top of source files.

package client

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/config"
)

// TestBuildClientOptions_WithExtraDriverOptions tests merging extra options.
func TestBuildClientOptions_WithExtraDriverOptions(t *testing.T) {
	cfg := config.DefaultConfig()
	extra1 := options.Client().SetDirect(true)
	extra2 := options.Client().SetAppName("override-app")

	clientOpts := BuildClientOptions(cfg, extra1, extra2)
	require.NotNil(t, clientOpts)

	assert.True(t, *clientOpts.Direct)
	assert.Equal(t, "override-app", *clientOpts.AppName)
}

// TestNewOptions_And_WithDriverOptions tests options container evaluation.
func TestNewOptions_And_WithDriverOptions(t *testing.T) {
	driverOpt1 := options.Client().SetDirect(true)
	driverOpt2 := options.Client().SetAppName("test-app")

	opts := NewOptions(WithDriverOptions(driverOpt1, nil, driverOpt2), nil)
	require.NotNil(t, opts)
	require.Len(t, opts.DriverOptions, 2)
	assert.Same(t, driverOpt1, opts.DriverOptions[0])
	assert.Same(t, driverOpt2, opts.DriverOptions[1])
}

// TestNewOptions_Empty tests NewOptions when no options are provided.
func TestNewOptions_Empty(t *testing.T) {
	opts := NewOptions()
	require.NotNil(t, opts)
	assert.Empty(t, opts.DriverOptions)
}

// TestBuildClientOptions_WithNilExtraOptions tests extra options when empty or nil.
func TestBuildClientOptions_WithNilExtraOptions(t *testing.T) {
	cfg := config.DefaultConfig()
	clientOpts := BuildClientOptions(cfg)
	require.NotNil(t, clientOpts)

	clientOptsWithNil := BuildClientOptions(cfg, nil)
	require.NotNil(t, clientOptsWithNil)
}

// TestBuildClientOptions_Firestore tests that Firestore configurations generate
// appropriate driver ClientOptions with TLS, load balancing, and SCRAM-SHA-256.
func TestBuildClientOptions_Firestore(t *testing.T) {
	t.Run("BuildClientOptions applies firestore defaults and settings", func(t *testing.T) {
		cfg := createFirestoreTestConfig()
		clientOpts := BuildClientOptions(cfg)
		require.NotNil(t, clientOpts)

		expectedURI := "mongodb://unreach_user:unreach_pass@test-project.firestore.goog:443/" +
			"?uuidRepresentation=unspecified&tls=true&loadBalanced=true&retryWrites=false" +
			"&authMechanism=SCRAM-SHA-256"
		assert.Equal(t, expectedURI, clientOpts.GetURI())

		require.NotNil(t, clientOpts.LoadBalanced)
		assert.True(t, *clientOpts.LoadBalanced)

		require.NotNil(t, clientOpts.RetryWrites)
		assert.False(t, *clientOpts.RetryWrites)

		assert.NotNil(t, clientOpts.TLSConfig)

		require.NotNil(t, clientOpts.Auth)
		assert.Equal(t, "SCRAM-SHA-256", clientOpts.Auth.AuthMechanism)
		assert.Equal(t, "unreach_user", clientOpts.Auth.Username)
	})

	t.Run("BuildClientOptionsWithTLS enforces TLS=true even when enableTLS is false for firestore", func(t *testing.T) {
		cfg := createFirestoreTestConfig()
		clientOpts := BuildClientOptionsWithTLS(cfg, false)
		require.NotNil(t, clientOpts)

		expectedURI := "mongodb://unreach_user:unreach_pass@test-project.firestore.goog:443/" +
			"?uuidRepresentation=unspecified&tls=true&loadBalanced=true&retryWrites=false" +
			"&authMechanism=SCRAM-SHA-256"
		assert.Equal(t, expectedURI, clientOpts.GetURI())

		require.NotNil(t, clientOpts.LoadBalanced)
		assert.True(t, *clientOpts.LoadBalanced)

		require.NotNil(t, clientOpts.RetryWrites)
		assert.False(t, *clientOpts.RetryWrites)

		assert.NotNil(t, clientOpts.TLSConfig)
	})
}
