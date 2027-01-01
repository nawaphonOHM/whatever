/*
This is the text that must appear at the top of source files.
*/

package core_test

import (
	"bytes"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

const (
	// concurrentGoroutines is the number of workers writing log records concurrently.
	concurrentGoroutines = 10
	// logsPerGoroutine is the number of records written by each worker.
	logsPerGoroutine = 20
)

func TestGCPHandlerConcurrentWrites(t *testing.T) {
	var buf bytes.Buffer

	handler := core.NewGCPHandler(&buf, nil)
	logger := slog.New(handler)

	launchWorkers(logger)
	verifyLogLines(t, buf.String())
}

// runWorkerLogs emits a worker's records and signals completion to the launcher.
func runWorkerLogs(logger *slog.Logger, wg *sync.WaitGroup, id int) {
	defer wg.Done()

	for j := range logsPerGoroutine {
		logger.Info("concurrent message", "worker_id", id, "iteration", j)
	}
}

// launchWorkers waits for all concurrent logging workers to finish.
func launchWorkers(logger *slog.Logger) {
	var wg sync.WaitGroup

	for i := range concurrentGoroutines {
		wg.Add(1)

		go runWorkerLogs(logger, &wg, i)
	}

	wg.Wait()
}

// verifyLogLines checks that every concurrent write produced a complete JSON record.
func verifyLogLines(t *testing.T, output string) {
	t.Helper()

	lines := strings.Split(strings.TrimSpace(output), "\n")
	expectedCount := concurrentGoroutines * logsPerGoroutine
	require.Len(t, lines, expectedCount)

	for _, line := range lines {
		entry := parseLogMap(t, []byte(line))
		assert.Equal(t, core.GCPSeverityInfo, entry[testKeySeverity])
	}
}
