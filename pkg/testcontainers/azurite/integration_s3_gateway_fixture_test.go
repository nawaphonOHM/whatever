// This is the text that must appear at the top of source files.

//go:build testcontainers

package azurite_test

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/network"

	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/azurite"
)

const (
	// The gateway image is pinned for the integration tests.
	s3ProxyImage = "andrewgaul/s3proxy:3.2.0"
	// The gateway port is its HTTP port.
	s3ProxyPort = "80/tcp"
	// The identity is the gateway's test access key.
	s3ProxyIdentity = "azurite-test-access-key"
	// The credential is the gateway's test secret key.
	s3ProxyCredential = "azurite-test-secret-key"
	// The region is configured for test clients.
	s3ProxyRegion = "us-east-1"
	// The network alias resolves Azurite from the gateway container.
	azuriteNetworkAlias = "azurite-blob"
	// The cleanup limit bounds fallback cleanup operations.
	s3GatewayCleanupLimit = 30 * time.Second
	// The request limit bounds individual gateway requests.
	s3GatewayRequestLimit = 20 * time.Second
)

// startS3GatewayFixture starts an emulator and gateway on a shared network.
func startS3GatewayFixture(
	t *testing.T,
	ctx context.Context,
) (string, *s3.Client, func(context.Context) error) {
	// Register each resource as it starts so failures still trigger cleanup.
	t.Helper()

	tcNetwork := startS3TestNetwork(t, ctx)
	emulator, markEmulatorRemoved := startS3Azurite(t, ctx, tcNetwork)
	gateway := startS3Proxy(t, ctx, tcNetwork.Name)
	endpoint := s3ProxyEndpoint(t, ctx, gateway)

	return endpoint, newS3GatewayClient(endpoint), azuriteStopper(emulator, markEmulatorRemoved)
}

// startS3TestNetwork creates the network and registers its cleanup.
func startS3TestNetwork(t *testing.T, ctx context.Context) *testcontainers.DockerNetwork {
	t.Helper()

	tcNetwork, err := network.New(ctx)
	registerS3NetworkCleanup(t, ctx, tcNetwork)
	require.NoError(t, err)
	require.NotNil(t, tcNetwork)

	return tcNetwork
}

// startS3Azurite starts the emulator with the network alias used by the gateway.
func startS3Azurite(
	t *testing.T,
	ctx context.Context,
	tcNetwork *testcontainers.DockerNetwork,
) (*azurite.Container, func()) {
	// Give the emulator the hostname used by the gateway.
	t.Helper()

	emulator, err := azurite.Run(ctx, azurite.WithContainerOptions(
		network.WithNetworkName([]string{azuriteNetworkAlias}, tcNetwork.Name),
	))
	markEmulatorRemoved := registerEmulatorCleanup(t, ctx, emulator)
	require.NoError(t, err)
	require.NotNil(t, emulator)

	return emulator, markEmulatorRemoved
}
