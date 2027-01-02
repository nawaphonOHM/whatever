// This is the text that must appear at the top of source files.

package config_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	storageconfig "github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/stretchr/testify/require"
)

type (
	// MissingContextKey identifies the value retained by graceful-exit logging.
	missingContextKey struct{}

	// MissingContextHandler captures the context supplied to graceful-exit logging.
	missingContextHandler struct {
		value any
		err   error
		msg   string
	}
)

func TestConfig_LoadContext_MissingBucketWithCanceledContext(t *testing.T) {
	t.Setenv("OHM9996_STORAGE_BUCKET", "")

	handler, exitCode := setupMissingContextWorker(t)
	ctx, cancel := context.WithCancel(context.WithValue(t.Context(), missingContextKey{}, "request-id"))
	cancel()

	cfg, err := storageconfig.LoadConfigContext(ctx)

	require.Zero(t, *exitCode)
	assertMissingContextOutcome(t, handler, cfg, err)
}

// assertMissingContextOutcome checks the missing-bucket error and detached log context.
func assertMissingContextOutcome(t *testing.T, handler *missingContextHandler, cfg any, err error) {
	t.Helper()

	require.Nil(t, cfg)
	require.ErrorContains(t, err, "OHM9996_STORAGE_BUCKET")
	require.Equal(t, "request-id", handler.value)
	require.NoError(t, handler.err)
	require.Contains(t, handler.msg, "missing required storage configuration keys")
}

// setupMissingContextWorker installs a synchronous worker that captures log context.
func setupMissingContextWorker(t *testing.T) (*missingContextHandler, *int) {
	t.Helper()

	handler := &missingContextHandler{}

	var exitCode int

	previousWorker := central.DefaultWorker()
	worker := central.New(slog.New(handler), 0, func(code int) { exitCode = code })

	central.SetDefaultWorker(worker)
	t.Cleanup(func() { central.SetDefaultWorker(previousWorker) })

	return handler, &exitCode
}

// Enabled reports that the context-capturing test handler accepts every log record.
func (h *missingContextHandler) Enabled(context.Context, slog.Level) bool {
	return h != nil
}

// Handle captures the context supplied to graceful-exit logging.
func (h *missingContextHandler) Handle(ctx context.Context, record slog.Record) error {
	h.value = ctx.Value(missingContextKey{})
	h.err = ctx.Err()
	h.msg = record.Message

	return nil
}

// WithAttrs preserves the context-capturing test handler.
func (h *missingContextHandler) WithAttrs([]slog.Attr) slog.Handler {
	return h
}

// WithGroup preserves the context-capturing test handler.
func (h *missingContextHandler) WithGroup(string) slog.Handler {
	return h
}
