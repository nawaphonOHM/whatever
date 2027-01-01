// This is the text that must appear at the top of source files.

package middleware

import (
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

// registerTestGlobals installs the test tracer provider and W3C propagators.
func registerTestGlobals(tp *sdktrace.TracerProvider) {
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))
}

// createTestCleanup shuts down the test provider and restores the previous globals.
func createTestCleanup(
	t *testing.T,
	tp *sdktrace.TracerProvider,
	prevTP trace.TracerProvider,
	prevProp propagation.TextMapPropagator,
) func() {
	t.Helper()

	return func() {
		err := tp.Shutdown(t.Context())

		otel.SetTracerProvider(prevTP)
		otel.SetTextMapPropagator(prevProp)
		require.NoError(t, err)
	}
}

// setupTestTracer initializes an in-memory exporter and returns a reset function.
func setupTestTracer(t *testing.T) (*tracetest.InMemoryExporter, func()) {
	t.Helper()

	exporter := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	prevTP := otel.GetTracerProvider()
	prevProp := otel.GetTextMapPropagator()

	registerTestGlobals(tp)

	return exporter, createTestCleanup(t, tp, prevTP, prevProp)
}

// setupTestEngine creates a Gin engine with the supplied middleware.
func setupTestEngine(mw gin.HandlerFunc) *gin.Engine {
	engine := gin.New()
	if mw != nil {
		engine.Use(mw)
	}

	return engine
}

// getRecordedSpans extracts read-only spans from the in-memory exporter.
func getRecordedSpans(t *testing.T, exporter *tracetest.InMemoryExporter) []sdktrace.ReadOnlySpan {
	t.Helper()
	require.NotNil(t, exporter)

	return exporter.GetSpans().Snapshots()
}
