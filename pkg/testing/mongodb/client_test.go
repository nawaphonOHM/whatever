// This is the text that must appear at the top of source files.

package mongodb_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	drivermongo "go.mongodb.org/mongo-driver/v2/mongo"

	internalmongodb "github.com/nawaphonOHM/whatever/v3/internal/testing/mongodb"
	productionmongodb "github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
	"github.com/nawaphonOHM/whatever/v3/pkg/testing/mongodb"
)

const (
	// The expectedDefaultPort is the default MongoDB port.
	expectedDefaultPort = 27017
	// The expectedDefaultMaxPool is the default maximum connection pool size.
	expectedDefaultMaxPool = uint64(100)
	// The expectedDefaultMinPool is the default minimum connection pool size.
	expectedDefaultMinPool = uint64(5)
	// The expectedConnectTimeout is the default connection timeout.
	expectedConnectTimeout = 10 * time.Second
	// The expectedServerTimeout is the default server selection timeout.
	expectedServerTimeout = 5 * time.Second
	// The expectedSocketTimeout is the default socket timeout.
	expectedSocketTimeout = 10 * time.Second
	// The expectedIdleTimeout is the default maximum idle time.
	expectedIdleTimeout = 10 * time.Minute
	// The expectedDefaultProtocol is the default URI scheme.
	expectedDefaultProtocol = "mongodb"
	// The expectedDefaultHost is the default MongoDB host.
	expectedDefaultHost = "localhost"
	// The expectedDefaultUUID is the default UUID representation.
	expectedDefaultUUID = "unspecified"
)

func TestConstants(t *testing.T) {
	assert.Equal(t, expectedDefaultHost, mongodb.DefaultHost)
	assert.Equal(t, expectedDefaultPort, mongodb.DefaultPort)
	assert.Equal(t, expectedDefaultProtocol, mongodb.DefaultProtocol)
	assert.Equal(t, expectedConnectTimeout, mongodb.DefaultConnectTimeout)
	assert.Equal(t, expectedServerTimeout, mongodb.DefaultServerSelectionTimeout)
	assert.Equal(t, expectedSocketTimeout, mongodb.DefaultSocketTimeout)
	assert.Equal(t, expectedIdleTimeout, mongodb.DefaultMaxConnIdleTime)
	assert.Equal(t, expectedDefaultMaxPool, mongodb.DefaultMaxPoolSize)
	assert.Equal(t, expectedDefaultMinPool, mongodb.DefaultMinPoolSize)
	assert.Equal(t, expectedDefaultUUID, mongodb.DefaultUUIDRepresentation)
}

func TestSentinelErrors(t *testing.T) {
	sentinels := []struct {
		actual   error
		expected error
	}{
		{mongodb.ErrNilClient, internalmongodb.ErrNilClient},
		{mongodb.ErrNilConfig, internalmongodb.ErrNilConfig},
		{mongodb.ErrEmptyURI, internalmongodb.ErrEmptyURI},
		{mongodb.ErrInvalidPort, internalmongodb.ErrInvalidPort},
		{mongodb.ErrNilTestingTB, internalmongodb.ErrNilTestingTB},
	}

	for i := range sentinels {
		sentinel := &sentinels[i]
		require.Error(t, sentinel.actual)
		assert.ErrorIs(t, sentinel.actual, sentinel.expected)
	}
}

func TestErrNoDocumentsAlias(t *testing.T) {
	err := mongodb.ErrNoDocuments

	assert.ErrorIs(t, err, drivermongo.ErrNoDocuments)
	assert.ErrorIs(t, fmt.Errorf("query failed: %w", err), drivermongo.ErrNoDocuments)
	assert.Same(t, productionmongodb.ErrNoDocuments, err)
}

func TestNilTestClient(t *testing.T) {
	var c *mongodb.TestClient

	ctx := context.Background()

	// False positive: calling methods on this nil receiver is intentional nil-safety coverage;
	// proof: TestNilTestClient in client_test.go.
	assert.Nil(t, c.Database())
	assert.Nil(t, c.Collection("users"))
	assert.Nil(t, c.RawClient())
	assert.Nil(t, c.Client())
	assert.ErrorIs(t, c.Ping(ctx), mongodb.ErrNilClient)
	assert.ErrorIs(t, c.Disconnect(ctx), mongodb.ErrNilClient)
	assert.ErrorIs(t, c.Close(), mongodb.ErrNilClient)

	assertNilClientFixtures(ctx, t, c)
}

func TestNewClient_NilRaw(t *testing.T) {
	c := mongodb.NewClient(nil, "testdb")
	require.NotNil(t, c)
	assert.Nil(t, c.Database())
	assert.Nil(t, c.Collection("users"))
	assert.Nil(t, c.RawClient())
	assert.ErrorIs(t, c.Ping(context.Background()), mongodb.ErrNilClient)
}

// assertNilClientFixtures checks fixture operations on a nil client.
func assertNilClientFixtures(ctx context.Context, t *testing.T, c *mongodb.TestClient) {
	t.Helper()
	assert.ErrorIs(t, c.DropDatabase(ctx), mongodb.ErrNilClient)
	assert.ErrorIs(t, c.DropCollection(ctx, "users"), mongodb.ErrNilClient)

	_, err := c.ListCollectionNames(ctx)
	assert.ErrorIs(t, err, mongodb.ErrNilClient)
	assert.ErrorIs(t, c.TruncateCollections(ctx), mongodb.ErrNilClient)
}
