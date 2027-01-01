// This is the text that must appear at the top of source files.

package client

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/config"
)

const (
	testCustomProbeDur = 5 * time.Second
	testNegativeDur    = -1 * time.Second
	testProbeHelperURI = "mongodb://127.0.0.1:59999"
	testDBName         = "testdb"
)

// TestResolveProbeTimeout verifies default and configured probe timeouts.
func TestResolveProbeTimeout(t *testing.T) {
	assert.Equal(t, defaultProbeTimeout, resolveProbeTimeout(nil))

	cfgZero := &config.Config{}
	assert.Equal(t, defaultProbeTimeout, resolveProbeTimeout(cfgZero))

	cfgCustom := &config.Config{SocketTimeout: testCustomProbeDur}
	assert.Equal(t, testCustomProbeDur, resolveProbeTimeout(cfgCustom))
}

// TestProbeTimeoutContextHelpers verifies context timeout storage and defaults.
func TestProbeTimeoutContextHelpers(t *testing.T) {
	ctx := t.Context()
	assert.Equal(t, defaultProbeTimeout, probeTimeoutFromContext(ctx))

	ctxCustom := withProbeTimeout(ctx, testCustomProbeDur)
	assert.Equal(t, testCustomProbeDur, probeTimeoutFromContext(ctxCustom))

	ctxZero := withProbeTimeout(ctx, 0)
	assert.Equal(t, defaultProbeTimeout, probeTimeoutFromContext(ctxZero))

	ctxNegative := withProbeTimeout(ctx, testNegativeDur)
	assert.Equal(t, defaultProbeTimeout, probeTimeoutFromContext(ctxNegative))
}

// TestResolveDatabaseHelpers verifies database names and collection selection.
func TestResolveDatabaseHelpers(t *testing.T) {
	assert.Equal(t, "admin", resolveDBName(""))
	assert.Equal(t, "mydb", resolveDBName("mydb"))
	assert.Empty(t, resolveDatabaseName(nil))

	cfg := &config.Config{Database: "customdb"}
	assert.Equal(t, "customdb", resolveDatabaseName(cfg))

	assert.Equal(t, "probe", chooseTargetColl(nil))
	assert.Equal(t, "probe", chooseTargetColl(make([]string, 0)))

	colls := []string{"coll1", "coll2", "coll3"}
	assert.Contains(t, colls, chooseTargetColl(colls))
}

// TestProbeListCollections_DisconnectedClient verifies listing failures on a disconnected client.
func TestProbeListCollections_DisconnectedClient(t *testing.T) {
	_, db := getDisconnectedDatabase(t)
	_, errNoMax := probeListCollectionsWithoutMaxTime(t.Context(), db, testCustomProbeDur)
	assert.ErrorContains(t, errNoMax, errStep2Substr)

	_, errNoMaxZero := probeListCollectionsWithoutMaxTime(t.Context(), db, 0)
	assert.ErrorContains(t, errNoMaxZero, errStep2Substr)

	errWithMax := probeListCollectionsWithMaxTime(t.Context(), db, testCustomProbeDur)
	assert.ErrorContains(t, errWithMax, errStep3Substr)

	errWithMaxZero := probeListCollectionsWithMaxTime(t.Context(), db, 0)
	assert.ErrorContains(t, errWithMaxZero, errStep3Substr)
}

// TestProbeDocumentAndClient_DisconnectedClient verifies probe failures on disconnected and nil clients.
func TestProbeDocumentAndClient_DisconnectedClient(t *testing.T) {
	rawClient, db := getDisconnectedDatabase(t)
	assert.ErrorContains(t, probeDocument(t.Context(), db, "probe"), errStep4Substr)

	c := NewClient(rawClient, testDBName)
	assert.Error(t, defaultProbeClient(t.Context(), c, testDBName))
	assert.Equal(t, ErrNilClient, defaultProbeClient(t.Context(), nil, testDBName))
}

func getDisconnectedDatabase(t *testing.T) (*mongo.Client, *mongo.Database) {
	t.Helper()

	rawClient, err := mongo.Connect(options.Client().ApplyURI(testProbeHelperURI))
	require.NoError(t, err)
	require.NoError(t, rawClient.Disconnect(t.Context()))

	return rawClient, rawClient.Database(testDBName)
}
