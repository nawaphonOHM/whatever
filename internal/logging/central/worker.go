package central

import (
	"log/slog"
	"os"
	"sync"
)

type (
	// QueuedLogEvent preserves per-event processing context without storing it on LogEvent.
	QueuedLogEvent struct {
		event   *LogEvent
		process func()
	}

	// Worker is the central background worker goroutine that processes log events.
	Worker struct {
		ch       chan *QueuedLogEvent
		logger   *slog.Logger
		exitFunc func(int)
		stopCh   chan struct{}
		wg       sync.WaitGroup
		mu       sync.RWMutex
		syncMode bool
		started  bool
		closed   bool
	}
)

const (
	// DefaultBufferSize is the default capacity for the central log channel.
	DefaultBufferSize = 4096
)

// New creates a new central log Worker.
// If bufferSize == 0, the worker operates in synchronous mode.
// If bufferSize > 0, the worker operates in asynchronous background mode.
// A negative buffer size selects DefaultBufferSize. A nil logger delegates to
// the current slog default, and a nil exitFunc defaults to [os.Exit].
func New(logger *slog.Logger, bufferSize int, exitFunc func(int)) *Worker {
	resolvedLogger := resolveLogger(logger)
	resolvedExit := resolveExitFunc(exitFunc)
	if bufferSize == 0 {
		return &Worker{
			logger:   resolvedLogger,
			exitFunc: resolvedExit,
			syncMode: true,
		}
	}

	resolvedBuffer := resolveBufferSize(bufferSize)

	return &Worker{
		ch:       make(chan *QueuedLogEvent, resolvedBuffer),
		logger:   resolvedLogger,
		exitFunc: resolvedExit,
		stopCh:   make(chan struct{}),
		syncMode: false,
	}
}

// Start launches the dedicated background goroutine named "central log".
func (wk *Worker) Start() {
	if wk == nil {
		return
	}

	wk.mu.Lock()
	defer wk.mu.Unlock()

	if !wk.canStart() {
		return
	}

	wk.started = true
	wk.wg.Add(1)

	go wk.centralLogLoop()
}

// centralLogLoop runs the central log worker background loop.
func (wk *Worker) centralLogLoop() {
	defer wk.wg.Done()

	wk.runLoop()
}

// IsSync reports whether the worker runs synchronously.
func (wk *Worker) IsSync() bool {
	if wk == nil {
		return false
	}

	return wk.syncMode
}

// SetExitFunc updates the exit function.
func (wk *Worker) SetExitFunc(fn func(int)) {
	if wk == nil {
		return
	}

	wk.mu.Lock()
	defer wk.mu.Unlock()

	wk.exitFunc = resolveExitFunc(fn)
}

// ExitFunc returns the current exit function.
func (wk *Worker) ExitFunc() func(int) {
	if wk == nil {
		return os.Exit
	}

	wk.mu.RLock()
	defer wk.mu.RUnlock()

	return wk.exitFunc
}
