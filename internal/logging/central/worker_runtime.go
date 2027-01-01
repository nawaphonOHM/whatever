/* This is the text that must appear at the top of source files. */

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

// canStart checks the lifecycle state while the worker lock is held.
func (wk *Worker) canStart() bool {
	return !wk.syncMode && !wk.started && !wk.closed
}

// runLoop processes events until the worker is stopped.
func (wk *Worker) runLoop() {
	for {
		event, ok := wk.waitForEvent()
		if !ok {
			return
		}

		wk.processEvent(event)
	}
}

// waitForEvent waits for a queued event or the stop signal.
func (wk *Worker) waitForEvent() (*LogEvent, bool) {
	select {
	case event, ok := <-wk.ch:
		return event, ok
	case <-wk.stopCh:
		wk.drainPendingEvents()

		return nil, false
	}
}

// drainPendingEvents processes events already queued when the worker stops.
func (wk *Worker) drainPendingEvents() {
	for len(wk.ch) > 0 {
		wk.processEvent(<-wk.ch)
	}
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
func (wk *Worker) nextQueuedEvent() (*LogEvent, bool) {
	select {
	case event := <-wk.ch:
		return event, true
	default:
		return nil, false
	}
}
