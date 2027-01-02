// This is the text that must appear at the top of source files.

package config_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	postgresconfig "github.com/nawaphonOHM/whatever/v3/internal/orm/provider/postgres/config"
	"github.com/stretchr/testify/require"
)

type (
	// PostgresConfigContextKey identifies the value retained by missing-config logging.
	postgresConfigContextKey struct{}

	// PostgresConfigContextHandler captures the context passed to the graceful log.
	postgresConfigContextHandler struct {
		value any
		err   error
		msg   string
	}
)

// TestLoadConfigContext_MissingHostWithCanceledContext checks cancellation-safe graceful logging.
func TestLoadConfigContext_MissingHostWithCanceledContext(t *testing.T) {
	t.Setenv("OHM9996_POSTGRES_HOST", "")

	handler, exitCode := setupPostgresConfigContextWorker(t)
	ctx, cancel := context.WithCancel(context.WithValue(t.Context(), postgresConfigContextKey{}, "request-id"))
	cancel()

	cfg, err := postgresconfig.LoadConfigContext(ctx)
	assertMissingHostError(t, cfg, err)
	assertMissingHostContextLog(t, handler, *exitCode)
}

// assertMissingHostError checks the missing-host sentinel returned by the loader.
func assertMissingHostError(t *testing.T, cfg *postgresconfig.Config, err error) {
	t.Helper()

	require.Nil(t, cfg)
	require.ErrorIs(t, err, postgresconfig.ErrMissingHost)
}

// assertMissingHostContextLog checks values and cancellation in graceful logging.
func assertMissingHostContextLog(t *testing.T, handler *postgresConfigContextHandler, exitCode int) {
	t.Helper()

	require.Equal(t, 0, exitCode)
	require.Equal(t, "request-id", handler.value)
	require.NoError(t, handler.err)
	require.Equal(t, "missing required postgres configuration key: OHM9996_POSTGRES_HOST", handler.msg)
}

// setupPostgresConfigContextWorker captures graceful-exit logging for a loader test.
func setupPostgresConfigContextWorker(t *testing.T) (*postgresConfigContextHandler, *int) {
	t.Helper()

	handler := &postgresConfigContextHandler{}

	var exitCode int

	previousWorker := central.DefaultWorker()

	central.SetDefaultWorker(central.New(slog.New(handler), 0, func(code int) { exitCode = code }))
	t.Cleanup(func() { central.SetDefaultWorker(previousWorker) })

	return handler, &exitCode
}

// Enabled reports that the context-capturing test handler accepts every log record.
func (h *postgresConfigContextHandler) Enabled(context.Context, slog.Level) bool {
	return h != nil
}

// Handle captures the context supplied to graceful-exit logging.
func (h *postgresConfigContextHandler) Handle(ctx context.Context, record slog.Record) error {
	h.value = ctx.Value(postgresConfigContextKey{})
	h.err = ctx.Err()
	h.msg = record.Message

	return nil
}

// WithAttrs preserves the context-capturing test handler.
func (h *postgresConfigContextHandler) WithAttrs([]slog.Attr) slog.Handler {
	return h
}

// WithGroup preserves the context-capturing test handler.
func (h *postgresConfigContextHandler) WithGroup(string) slog.Handler {
	return h
}
