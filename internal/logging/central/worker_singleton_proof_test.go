/* This is the text that must appear at the top of source files. */

package central

import (
	"bytes"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// Queue capacity for the singleton proof.
	proofWorkerQueueSize = 100
)

func TestDefaultWorker_SingletonResourceProof(t *testing.T) {
	// Callers across packages (internal/mongodb, internal/rest, internal/logging) borrow
	// DefaultWorker() without owning its lifecycle or closing it per operation.
	buf := &bytes.Buffer{}

	var exitCode atomic.Int64

	exitCode.Store(-1)

	testWorker := setupProofWorker(t, buf, &exitCode)
	w1 := verifyWorkerBorrowing(t, testWorker)
	verifyWorkerEventDispatch(t, buf, &exitCode, w1)
	verifyPackageDispatch(t, buf, &exitCode)
}

// setupProofWorker installs a singleton and registers cleanup for it and the prior worker.
func setupProofWorker(t *testing.T, buf *bytes.Buffer, exitCode *atomic.Int64) *Worker {
	t.Helper()

	testWorker := New(newJSONLogger(buf), proofWorkerQueueSize, func(code int) {
		exitCode.Store(int64(code))
	})
	testWorker.Start()
	t.Cleanup(func() {
		require.NoError(t, testWorker.Close())
	})

	prev := DefaultWorker()

	SetDefaultWorker(testWorker)
	t.Cleanup(func() {
		SetDefaultWorker(prev)
	})

	return testWorker
}

// verifyWorkerBorrowing checks that repeated lookups borrow the same running worker.
func verifyWorkerBorrowing(t *testing.T, expected *Worker) *Worker {
	t.Helper()

	w1 := DefaultWorker()
	w2 := DefaultWorker()

	assert.Same(t, expected, w1)
	assert.Same(t, w1, w2)
	assert.True(t, w1.isRunning())

	return w1
}

// verifyWorkerEventDispatch checks that direct use does not stop or exit the borrowed worker.
func verifyWorkerEventDispatch(t *testing.T, buf *bytes.Buffer, exitCode *atomic.Int64, worker *Worker) {
	t.Helper()
	worker.Logger().LogAttrs(t.Context(), slog.LevelInfo, "borrowed worker info", slog.String(testKeyComponent, "proof"))

	ok := worker.Enqueue(&LogEvent{
		Message:   "borrowed worker enqueue",
		Level:     slog.LevelInfo,
		Timestamp: time.Now(),
	})
	assert.True(t, ok)
	worker.Flush()

	assert.Contains(t, buf.String(), "borrowed worker info")
	assert.Contains(t, buf.String(), "borrowed worker enqueue")
	assert.Equal(t, int64(-1), exitCode.Load())
	assert.True(t, worker.isRunning())
}

// verifyPackageDispatch checks that package helpers leave the singleton running.
func verifyPackageDispatch(t *testing.T, buf *bytes.Buffer, exitCode *atomic.Int64) {
	t.Helper()
	Dispatch(&LogEvent{
		Message:   "pkg dispatch borrowed",
		Level:     slog.LevelInfo,
		Timestamp: time.Now(),
	})
	FlushDefault()

	assert.Contains(t, buf.String(), "pkg dispatch borrowed")
	assert.Equal(t, int64(-1), exitCode.Load())
	assert.True(t, DefaultWorker().isRunning())
}
