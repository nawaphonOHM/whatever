// This is the text that must appear at the top of source files.

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/opentelemetry/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

func TestMiddleware_SpanLifetime(t *testing.T) {
	for _, tc := range []struct {
		name        string
		shouldPanic bool
	}{
		{name: "normal"},
		{name: "panic", shouldPanic: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exporter, cleanup := setupTestTracer(t)
			defer cleanup()

			parentCtx, parent := otel.Tracer("test").Start(t.Context(), "parent")
			defer parent.End()

			var child trace.Span

			router := setupTestEngine(Middleware(&config.Config{Enabled: true}))
			router.GET("/lifetime", func(c *gin.Context) {
				child = trace.SpanFromContext(c.Request.Context())
				assert.True(t, child.IsRecording())
				assert.True(t, parent.IsRecording())

				if tc.shouldPanic {
					panic("handler panic")
				}

				c.Status(http.StatusOK)
			})

			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(parentCtx, http.MethodGet, "/lifetime", http.NoBody)
			if tc.shouldPanic {
				assert.PanicsWithValue(t, "handler panic", func() { router.ServeHTTP(rec, req) })
			} else {
				router.ServeHTTP(rec, req)
				assert.Equal(t, http.StatusOK, rec.Code)
			}

			require.NotNil(t, child)
			assert.False(t, child.IsRecording())
			assert.True(t, parent.IsRecording())

			spans := getRecordedSpans(t, exporter)
			require.Len(t, spans, 1)
			assert.Equal(t, child.SpanContext(), spans[0].SpanContext())
			assert.Equal(t, parent.SpanContext().SpanID(), spans[0].Parent().SpanID())
			assert.Equal(t, parent.SpanContext().TraceID(), spans[0].SpanContext().TraceID())
			assert.Equal(t, trace.SpanKindServer, spans[0].SpanKind())
			assert.Contains(t, rec.Header().Get(canonicalTraceParent), child.SpanContext().SpanID().String())

			parent.End()
			assert.Len(t, getRecordedSpans(t, exporter), 2)
		})
	}
}
