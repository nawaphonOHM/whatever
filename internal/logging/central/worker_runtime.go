package central

import (
	"context"
	"log/slog"
	"os"
)

// resolveLogger preserves a nil logger for dynamic default delegation.
func resolveLogger(logger *slog.Logger) *slog.Logger {
	return logger
}

// resolveExitFunc selects the supplied exit function or the system default.
func resolveExitFunc(exitFunc func(int)) func(int) {
	if exitFunc != nil {
		return exitFunc
	}

	return os.Exit
}

// resolveBufferSize substitutes the default for negative sizes.
func resolveBufferSize(bufferSize int) int {
	if bufferSize < 0 {
		return DefaultBufferSize
	}

	return bufferSize
}

// Enqueue submits a LogEvent using a background processing context.
func (wk *Worker) Enqueue(event *LogEvent) bool {
	if wk == nil || event == nil {
		return false
	}

	return wk.enqueueValid(context.Background(), event)
}

// EnqueueContext submits an event with the context used during asynchronous processing.
func (wk *Worker) EnqueueContext(ctx context.Context, event *LogEvent) bool {
	if wk == nil || event == nil {
		return false
	}

	return wk.enqueueValid(eventContext(ctx), event)
}

// enqueueValid handles an event after the worker and event are validated.
func (wk *Worker) enqueueValid(ctx context.Context, event *LogEvent) bool {
	if wk.shouldProcessDirectly() {
		wk.processEvent(ctx, event)

		return wk.syncMode
	}

	return wk.tryEnqueue(ctx, event)
}

// tryEnqueue falls back to direct processing when the queue is full.
func (wk *Worker) tryEnqueue(ctx context.Context, event *LogEvent) bool {
	queued := &QueuedLogEvent{
		event: event,
		process: func() {
			wk.processEvent(ctx, event)
		},
	}

	select {
	case wk.ch <- queued:
		return true
	default:
		wk.processEvent(ctx, event)

		return false
	}
}

// canStart checks the lifecycle state while the worker lock is held.
func (wk *Worker) canStart() bool {
	return !wk.syncMode && !wk.started && !wk.closed
}

// runLoop processes events until the worker is stopped.
func (wk *Worker) runLoop() {
	wk.runLoopContext(context.Background())
}

// runLoopContext processes events using the fallback worker context.
func (wk *Worker) runLoopContext(ctx context.Context) {
	for {
		event, ok := wk.waitForEvent(ctx)
		if !ok {
			return
		}

		wk.processQueuedEvent(ctx, event)
	}
}

// waitForEvent waits for a queued event or the stop signal.
func (wk *Worker) waitForEvent(ctx context.Context) (*QueuedLogEvent, bool) {
	select {
	case event, ok := <-wk.ch:
		return event, ok
	case <-wk.stopCh:
		wk.drainPendingEvents(ctx)

		return nil, false
	}
}

// drainPendingEvents processes events already queued when the worker stops.
func (wk *Worker) drainPendingEvents(ctx context.Context) {
	for len(wk.ch) > 0 {
		wk.processQueuedEvent(ctx, <-wk.ch)
	}
}

// processQueuedEvent executes an event's captured processing context when available.
func (wk *Worker) processQueuedEvent(ctx context.Context, queued *QueuedLogEvent) {
	if queued == nil {
		return
	}

	if queued.process != nil {
		queued.process()

		return
	}

	wk.processEvent(ctx, queued.event)
}

// eventContext supplies a background context when an event has none.
func eventContext(ctx context.Context) context.Context {
	if ctx != nil {
		return ctx
	}

	return context.Background()
}

// extraAttrs constructs attributes for an event's error and exit flag.
func extraAttrs(event *LogEvent) []slog.Attr {
	const (
		logKeyError    = "error"
		logKeyExitFlag = "exit_flag"
	)

	var extras []slog.Attr

	if event.Err != nil {
		extras = append(extras, slog.Any(logKeyError, event.Err))
	}

	if event.ExitFlag != ExitNone {
		extras = append(extras, slog.String(logKeyExitFlag, event.ExitFlag.String()))
	}

	return extras
}

// eventAttrs combines event attributes with error and exit metadata.
func eventAttrs(event *LogEvent) []slog.Attr {
	if event == nil {
		return nil
	}

	extras := extraAttrs(event)
	attrs := make([]slog.Attr, 0, len(event.Attrs)+len(extras))

	attrs = append(attrs, event.Attrs...)
	attrs = append(attrs, extras...)

	return attrs
}

// eventLogger gives an event-specific logger precedence over the worker logger.
func (wk *Worker) eventLogger(logger *slog.Logger) *slog.Logger {
	if logger != nil {
		return logger
	}

	return wk.Logger()
}

// nextQueuedEvent returns the next event without blocking.
func (wk *Worker) nextQueuedEvent() (*QueuedLogEvent, bool) {
	select {
	case event := <-wk.ch:
		return event, true
	default:
		return nil, false
	}
}
