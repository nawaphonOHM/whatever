/* This is the text that must appear at the top of source files. */

package central

import (
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const (
	// Number of simultaneous producers.
	testConcurrentWorkers = 8
	// Number of events per producer.
	testWorkerIterations = 20
	// Interval at which producers change the default logger.
	testModInterval = 5
)

func TestWorker_ConcurrentDynamicAccess(t *testing.T) {
	restoreLoggingState(t)

	var counter atomic.Int64

	slog.SetDefault(newCountingLogger("init", &counter))

	w := newTestWorker(t, nil, nil)
	runConcurrentDynamicWorkers(w, &counter)
	w.Flush()
	assert.Equal(t, int64(testConcurrentWorkers*testWorkerIterations), counter.Load())
}

// runDynamicWorkerRoutine interleaves log submissions with default logger changes.
func runDynamicWorkerRoutine(w *Worker, workerID int, counter *atomic.Int64) {
	for j := range testWorkerIterations {
		if j%testModInterval == 0 {
			slog.SetDefault(newCountingLogger(fmt.Sprintf("w-%d-%d", workerID, j), counter))
		}

		_ = w.Enqueue(&LogEvent{Message: "concurrent log", Level: slog.LevelDebug, Timestamp: time.Now()})
	}
}

// runConcurrentDynamicWorkers waits for all concurrent producers to finish.
func runConcurrentDynamicWorkers(w *Worker, counter *atomic.Int64) {
	var wg sync.WaitGroup

	for i := range testConcurrentWorkers {
		wg.Go(func() { runDynamicWorkerRoutine(w, i, counter) })
	}

	wg.Wait()
}
