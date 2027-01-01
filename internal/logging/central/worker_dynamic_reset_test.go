/* This is the text that must appear at the top of source files. */

package central

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWorker_SetLoggerNil(t *testing.T) {
	restoreLoggingState(t)

	worker := newTestWorker(t, nil, nil)
	custPair := newLogPair("override")
	worker.SetLogger(custPair.logger)
	assert.Equal(t, custPair.logger, worker.Logger())

	p := newLogPair("dynamic-after-nil")
	slog.SetDefault(p.logger)
	worker.SetLogger(nil)
	assert.Equal(t, p.logger, worker.Logger())
}

func TestWorker_ResetLogger(t *testing.T) {
	restoreLoggingState(t)

	worker := newTestWorker(t, nil, nil)
	custPair := newLogPair("override")
	worker.SetLogger(custPair.logger)
	assert.Equal(t, custPair.logger, worker.Logger())

	p := newLogPair("dynamic-after-reset")
	slog.SetDefault(p.logger)
	worker.ResetLogger()
	assert.Equal(t, p.logger, worker.Logger())
}

func TestDefaultWorker_ResetDefaultLogger(t *testing.T) {
	restoreLoggingState(t)

	custPair := newLogPair("cust-default")
	DefaultWorker().SetLogger(custPair.logger)
	assert.Equal(t, custPair.logger, DefaultWorker().Logger())

	dynPair := newLogPair("dyn-default")
	slog.SetDefault(dynPair.logger)
	ResetDefaultLogger()
	assert.Equal(t, dynPair.logger, DefaultWorker().Logger())
}

func TestWorker_EventLoggerPrecedence(t *testing.T) {
	restoreLoggingState(t)

	defPair, evPair := newLogPair("default"), newLogPair("scoped")
	slog.SetDefault(defPair.logger)

	worker := newTestWorker(t, nil, nil)
	ok := worker.Enqueue(&LogEvent{
		Logger:    evPair.logger,
		Message:   "scoped event",
		Level:     slog.LevelInfo,
		Timestamp: time.Now(),
	})
	assert.True(t, ok)
	worker.Flush()
	assert.Contains(t, evPair.buf.String(), "scoped event")
	assert.Empty(t, defPair.buf.String())
}
