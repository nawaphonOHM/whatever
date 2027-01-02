package rest

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"
)

const (
	// logLevelError is the error severity used by the JSON logger.
	logLevelError = "ERROR"
	// logKeyLevel identifies the severity field in a JSON log entry.
	logKeyLevel = "level"
)

func TestStartREST_LifecycleLogging_Errors(t *testing.T) {
	t.Run("NilBlueprint", testPublicNilBlueprint)
	t.Run("ConfigLoadError", testPublicConfigError)
	t.Run("NilRegistration", testPublicNilRegistration)
	t.Run("ReservedPathConflict", testPublicReservedPath)
	t.Run("DuplicateRouteConflict", testPublicDuplicateRoute)
}

func TestStartREST_NilBlueprintLogging_TraceCorrelation(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	spanContext := newTraceTestSpanContext(t)
	ctx := trace.ContextWithSpanContext(t.Context(), spanContext)

	require.ErrorIs(t, startREST(ctx, nil), ErrNilBluePrint)

	entries := parseJSONLogEntries(t, buf.Bytes())
	nilEntry := findLogByMsg(entries, "failed to initialize REST server: blueprint is nil")
	require.NotNil(t, nilEntry)
	assert.Equal(t, spanContext.TraceID().String(), nilEntry["trace_id"])
	assert.Equal(t, spanContext.SpanID().String(), nilEntry["span_id"])
}

func TestStartREST_LifecycleLogging_PortInUse(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	l, port := occupyTCPPort(t)
	defer func() { require.NoError(t, l.Close()) }()

	setStartEnv(t, port)
	require.Error(t, StartREST(NewBluePrint()))
	assertPublicPortInUseLog(t, buf.Bytes())
}

// newTraceTestSpanContext returns a deterministic span context for log assertions.
func newTraceTestSpanContext(t *testing.T) trace.SpanContext {
	t.Helper()

	traceID, err := trace.TraceIDFromHex("0102030405060708090a0b0c0d0e0f10")
	require.NoError(t, err)

	spanID, err := trace.SpanIDFromHex("0102030405060708")
	require.NoError(t, err)

	return trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
	})
}

// assertPublicRouteRegError checks the severity and error detail of a route registration log.
func assertPublicRouteRegError(t *testing.T, data []byte, substr string) {
	t.Helper()

	entries := parseJSONLogEntries(t, data)
	routeEntry := findLogByMsg(entries, "failed to register REST routes")
	require.NotNil(t, routeEntry)
	assert.Equal(t, logLevelError, routeEntry[logKeyLevel])
	assert.Contains(t, routeEntry["error"], substr)
}

// makeSingleRouteBlueprint creates a blueprint containing one GET route.
func makeSingleRouteBlueprint(path Pathz) *BluePrint {
	api := &ExportableAPI{Path: path, Method: GET, Handler: func(Context) Response { return OK("ok") }}

	return NewBluePrint().WithAPIs(&RRestAPIRegistration{Apis: []*ExportableAPI{api}})
}

// makeDuplicateRouteBlueprint creates a blueprint containing two identical GET routes.
func makeDuplicateRouteBlueprint(path Pathz) *BluePrint {
	api1 := &ExportableAPI{Path: path, Method: GET, Handler: func(Context) Response { return OK("1") }}
	api2 := &ExportableAPI{Path: path, Method: GET, Handler: func(Context) Response { return OK("2") }}

	return NewBluePrint().WithAPIs(&RRestAPIRegistration{Apis: []*ExportableAPI{api1, api2}})
}

// testPublicNilBlueprint checks the error and log for a nil blueprint.
func testPublicNilBlueprint(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	require.ErrorIs(t, StartREST(nil), ErrNilBluePrint)

	entries := parseJSONLogEntries(t, buf.Bytes())
	nilEntry := findLogByMsg(entries, "failed to initialize REST server: blueprint is nil")
	require.NotNil(t, nilEntry)
	assert.Equal(t, logLevelError, nilEntry[logKeyLevel])
}

// testPublicConfigError checks the error log for invalid server configuration.
func testPublicConfigError(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	t.Setenv(envServerPort, "not-a-number")
	require.Error(t, StartREST(NewBluePrint()))

	entries := parseJSONLogEntries(t, buf.Bytes())
	cfgEntry := findLogByMsg(entries, "failed to load REST server config")
	require.NotNil(t, cfgEntry)
	assert.Equal(t, logLevelError, cfgEntry[logKeyLevel])
	assert.NotEmpty(t, cfgEntry["error"])
}

// testPublicNilRegistration checks the error log for a nil API registration.
func testPublicNilRegistration(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	t.Setenv(envGinMode, gin.TestMode)
	require.ErrorIs(t, StartREST(NewBluePrint().WithAPIs(nil)), ErrNilRegistration)
	assertPublicRouteRegError(t, buf.Bytes(), "registration cannot be nil")
}

// testPublicReservedPath checks the error log for a reserved route.
func testPublicReservedPath(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	t.Setenv(envGinMode, gin.TestMode)
	require.ErrorIs(t, StartREST(makeSingleRouteBlueprint("/health")), ErrReservedPath)
	assertPublicRouteRegError(t, buf.Bytes(), "reserved")
}

// testPublicDuplicateRoute checks the error log for duplicate routes.
func testPublicDuplicateRoute(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	t.Setenv(envGinMode, gin.TestMode)
	require.ErrorIs(t, StartREST(makeDuplicateRouteBlueprint("/ping")), ErrDuplicateRoute)
	assertPublicRouteRegError(t, buf.Bytes(), "duplicate")
}

// assertPublicPortInUseLog checks the logged startup failure for a bound port.
func assertPublicPortInUseLog(t *testing.T, data []byte) {
	t.Helper()

	entries := parseJSONLogEntries(t, data)
	failEntry := findLogByMsg(entries, "REST server failed to start")
	require.NotNil(t, failEntry)
	assert.Equal(t, logLevelError, failEntry[logKeyLevel])
	assert.NotEmpty(t, failEntry["error"])
}
