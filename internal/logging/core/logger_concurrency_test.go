/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"bytes"
	"strings"
	"sync"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
)

type (
	// A syncedWriter serializes writes to the shared buffer in concurrency tests.
	syncedWriter struct {
		mu  *sync.Mutex
		buf *bytes.Buffer
	}
)

const (
	// The worker count controls the number of concurrent logging goroutines.
	testWorkerCount = 10
	// The iteration count controls how many messages each worker emits.
	testIterationCount = 20
	// The expected line count is the number of messages emitted by all workers.
	testExpectedLineCount = 200
)

// Write serializes access to the underlying buffer.
func (s *syncedWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.buf.Write(p)
}

func TestLogger_ConcurrentLogging(t *testing.T) {
	buf := &bytes.Buffer{}

	var mu sync.Mutex

	syncedBuf := &syncedWriter{mu: &mu, buf: buf}

	l := NewJSON(syncedBuf, config.LevelDebug)
	runConcurrentWorkers(l, testWorkerCount, testIterationCount)
	assert.Equal(t, testExpectedLineCount, countSyncedLines(&mu, buf))
}

func TestLogger_ConcurrentDefaultAccess(t *testing.T) {
	const count = 50

	var wg sync.WaitGroup

	for range count {
		wg.Go(func() {
			l := Default()
			assert.NotNil(t, l)
			assert.NotNil(t, l.Slog())
		})
	}

	wg.Wait()
}

func TestLogger_ConcurrentSetDefaultAndLogging(t *testing.T) {
	buf := &bytes.Buffer{}

	var mu sync.Mutex

	syncedBuf := &syncedWriter{mu: &mu, buf: buf}
	cleanup := SetTestLogger(NewJSON(syncedBuf, config.LevelDebug))

	defer cleanup()

	const count = 20

	var wg sync.WaitGroup

	runConcurrentSetDefaultWorkers(&wg, count)
	wg.Wait()
	assert.Equal(t, count, countSyncedLines(&mu, buf))
}

// spawnWorker logs the requested number of messages and signals completion.
func spawnWorker(l *Logger, id, iterations int, done chan<- struct{}) {
	for j := range iterations {
		l.Debug("concurrent log", "worker", id, "iteration", j)
	}

	done <- struct{}{}
}

// runConcurrentWorkers waits for all logging goroutines to finish submitting messages.
func runConcurrentWorkers(l *Logger, count, iterations int) {
	done := make(chan struct{}, count)
	for i := range count {
		go spawnWorker(l, i, iterations, done)
	}

	for range count {
		<-done
	}
}

// runConcurrentSetDefaultWorkers starts goroutines that log and access the global logger.
func runConcurrentSetDefaultWorkers(wg *sync.WaitGroup, count int) {
	for i := range count {
		wg.Go(func() {
			Info("concurrent global msg", "id", i)

			_ = Default()
		})
	}
}

// countSyncedLines counts trimmed output lines while holding the writer's mutex.
func countSyncedLines(mu *sync.Mutex, buf *bytes.Buffer) int {
	mu.Lock()
	defer mu.Unlock()

	return len(strings.Split(strings.TrimSpace(buf.String()), "\n"))
}
