package mongodb

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/client"
)

const (
	// The testCustomProbeDur is a positive custom timeout for probe tests.
	testCustomProbeDur = 5 * time.Second
	// The testNegativeDur exercises fallback to the default timeout.
	testNegativeDur = -1 * time.Second
	// The testProbeHelperURI identifies an unreachable test server.
	testProbeHelperURI = "mongodb://127.0.0.1:59999"
	// The testDBName names the database used by probe tests.
	testDBName = "testdb"
)

var (
	// ErrTestCustomProbe is a custom mock probe failure.
	ErrTestCustomProbe = errors.New("custom mock probe error")
	// ErrTestTemporaryProbe is a temporary mock probe failure.
	ErrTestTemporaryProbe = errors.New("temporary error")
	// ErrTestProbeStep2Deadline is a step-two deadline failure.
	ErrTestProbeStep2Deadline = errors.New(errStep2Substr + ": deadline")
	// ErrTestProbeStep3Failure is a step-three server error.
	ErrTestProbeStep3Failure = errors.New(errStep3Substr + ": server error")
	// ErrTestProbeStep4Failure is a step-four document error.
	ErrTestProbeStep4Failure = errors.New(errStep4Substr + ` "users": err`)
	// ErrTestProbeStep2Canceled is a step-two cancellation failure.
	ErrTestProbeStep2Canceled = errors.New(errStep2Substr + ": context canceled")
	// ErrTestSimulatedProbe is a generic simulated probe failure.
	ErrTestSimulatedProbe = errors.New("simulated probe error")
	// ErrTestSimulatedPing is a generic simulated ping failure.
	ErrTestSimulatedPing = errors.New("simulated ping error")
	// ErrTestTLSReset is a reset TCP connection during TLS fallback.
	ErrTestTLSReset = errors.New("read tcp 127.0.0.1:443: read: connection reset by peer")
	// ErrTestTLSIncompleteRead is an incomplete read during TLS fallback.
	ErrTestTLSIncompleteRead = errors.New("incomplete read of full message: connection reset by peer")
	// ErrTestTLSWriteBrokenPipe is a broken pipe during TLS fallback.
	ErrTestTLSWriteBrokenPipe = errors.New("write: broken pipe")
	// ErrTestTLSServerSelectionTimeout is a server selection timeout during TLS fallback.
	ErrTestTLSServerSelectionTimeout = errors.New("server selection error: context deadline exceeded")
	// ErrTestTLSReadReset is a reset TCP connection during a URI retry.
	ErrTestTLSReadReset = errors.New("read: connection reset by peer")
	// ErrTestConnectionRefused is a refused connection.
	ErrTestConnectionRefused = errors.New("connection refused")
	// ErrTestServerRequiresTLS signals that a server requires TLS.
	ErrTestServerRequiresTLS = errors.New("server requires TLS")
	// ErrTestSSLHandshake is a failed SSL handshake.
	ErrTestSSLHandshake = errors.New("failed ssl handshake")
	// ErrTestConnectionClosed is a closed connection.
	ErrTestConnectionClosed = errors.New("connection closed")
	// ErrTestConnectionReset is a reset connection.
	ErrTestConnectionReset = errors.New("connection reset by peer")
	// ErrTestIncompleteRead is an incomplete message read.
	ErrTestIncompleteRead = errors.New("incomplete read of full message")
	// ErrTestBrokenPipe is a broken pipe error.
	ErrTestBrokenPipe = errors.New("broken pipe")
	// ErrTestServerSelection is a generic server selection error.
	ErrTestServerSelection = errors.New("server selection error")
	// ErrTestTLSReadIncomplete is an incomplete TCP read during TLS fallback.
	ErrTestTLSReadIncomplete = errors.New("incomplete read of full message: read tcp: connection reset by peer")
)

func TestResolveProbeTimeout(t *testing.T) {
	assert.Equal(t, DefaultSocketTimeout, resolveProbeTimeout(nil))

	oZero := &Options{}
	assert.Equal(t, DefaultSocketTimeout, resolveProbeTimeout(oZero))

	oCustom := &Options{SocketTimeout: testCustomProbeDur}
	assert.Equal(t, testCustomProbeDur, resolveProbeTimeout(oCustom))
}

func TestProbeTimeoutContextHelpers(t *testing.T) {
	ctx := context.Background()
	assert.Equal(t, DefaultSocketTimeout, probeTimeoutFromContext(ctx))

	ctxCustom := withProbeTimeout(ctx, testCustomProbeDur)
	assert.Equal(t, testCustomProbeDur, probeTimeoutFromContext(ctxCustom))

	ctxZero := withProbeTimeout(ctx, 0)
	assert.Equal(t, DefaultSocketTimeout, probeTimeoutFromContext(ctxZero))

	ctxNegative := withProbeTimeout(ctx, testNegativeDur)
	assert.Equal(t, DefaultSocketTimeout, probeTimeoutFromContext(ctxNegative))
}

func TestResolveDatabaseHelpers(t *testing.T) {
	assert.Equal(t, "admin", resolveDBName(""))
	assert.Equal(t, "mydb", resolveDBName("mydb"))
	assert.Empty(t, resolveDatabaseName(nil))

	o := &Options{Database: "customdb"}
	assert.Equal(t, "customdb", resolveDatabaseName(o))

	assert.Equal(t, "probe", chooseTargetColl(nil))
	assert.Equal(t, "probe", chooseTargetColl(make([]string, 0)))

	colls := []string{"coll1", "coll2", "coll3"}
	assert.Contains(t, colls, chooseTargetColl(colls))
}

func TestProbeListCollections_DisconnectedClient(t *testing.T) {
	_, db := getDisconnectedDatabase(t)
	_, errNoMax := probeListCollectionsWithoutMaxTime(context.Background(), db, testCustomProbeDur)
	assert.ErrorContains(t, errNoMax, errStep2Substr)

	_, errNoMaxZero := probeListCollectionsWithoutMaxTime(context.Background(), db, 0)
	assert.ErrorContains(t, errNoMaxZero, errStep2Substr)

	errWithMax := probeListCollectionsWithMaxTime(context.Background(), db, testCustomProbeDur)
	assert.ErrorContains(t, errWithMax, errStep3Substr)

	errWithMaxZero := probeListCollectionsWithMaxTime(context.Background(), db, 0)
	assert.ErrorContains(t, errWithMaxZero, errStep3Substr)
}

func TestProbeDocumentAndClient_DisconnectedClient(t *testing.T) {
	rawClient, db := getDisconnectedDatabase(t)
	assert.ErrorContains(t, probeDocument(context.Background(), db, "probe"), errStep4Substr)

	c := client.NewClient(rawClient, testDBName)
	assert.Equal(t, ErrNilClient, defaultProbeClient(context.Background(), nil, testDBName))
	require.Error(t, defaultProbeClient(context.Background(), c, testDBName))
}

func TestSetMockProbe_OverridesAndRestores(t *testing.T) {
	restore := SetMockProbe(func(context.Context, *client.Client, string) error {
		return ErrTestCustomProbe
	})

	defer restore()

	assert.Equal(t, ErrTestCustomProbe, probeClient(t.Context(), nil, testDBName))

	restore()
	assert.Equal(t, ErrNilClient, probeClient(t.Context(), nil, testDBName))
}

func TestSetMockProbe_NilRestoresDefault(t *testing.T) {
	restore := SetMockProbe(func(context.Context, *client.Client, string) error {
		return ErrTestTemporaryProbe
	})
	defer restore()

	SetMockProbe(nil)
	assert.Equal(t, ErrNilClient, probeClient(context.Background(), nil, testDBName))
}

// getDisconnectedDatabase creates a client and database handle after disconnecting the client.
func getDisconnectedDatabase(t *testing.T) (*mongo.Client, *mongo.Database) {
	t.Helper()

	rawClient, err := mongo.Connect(options.Client().ApplyURI(testProbeHelperURI))
	require.NoError(t, err)
	require.NoError(t, rawClient.Disconnect(context.Background()))

	db := rawClient.Database(testDBName)

	return rawClient, db
}
