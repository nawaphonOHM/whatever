package central

import (
	"context"
	"log/slog"
)

// processEvent formats and dispatches a single LogEvent to slog.
func (wk *Worker) processEvent(ctx context.Context, event *LogEvent) {
	if event == nil {
		return
	}

	if event.flushCh != nil {
		close(event.flushCh)

		return
	}

	attrs := eventAttrs(event)
	targetLogger := wk.eventLogger(event.Logger)
	targetLogger.LogAttrs(ctx, event.Level, event.Message, attrs...)
	wk.handleExitEvent(ctx, event, targetLogger)
}

// handleExitEvent ignores nil events and dispatches exit requests.
func (wk *Worker) handleExitEvent(ctx context.Context, event *LogEvent, logger *slog.Logger) {
	if event == nil {
		return
	}

	wk.dispatchExit(ctx, event, logger)
}

// dispatchExit selects the appropriate exit procedure for an event.
func (wk *Worker) dispatchExit(ctx context.Context, event *LogEvent, logger *slog.Logger) {
	if event.ExitFlag == ExitAbnormal {
		wk.handleAbnormalExit(ctx, event, logger)

		return
	}

	if event.ExitFlag == ExitGraceful {
		wk.handleGracefulExit(ctx)
	}
}

// handleAbnormalExit logs the stack and drains the queue before invoking exit.
func (wk *Worker) handleAbnormalExit(ctx context.Context, event *LogEvent, logger *slog.Logger) {
	logAbnormalStack(ctx, event, logger)

	flushes := wk.drainChannel(ctx)
	wk.invokeExit(1)
	closeFlushChannels(flushes)
}

// handleGracefulExit drains the queue before invoking exit.
func (wk *Worker) handleGracefulExit(ctx context.Context) {
	flushes := wk.drainChannel(ctx)
	wk.invokeExit(0)
	closeFlushChannels(flushes)
}

// drainChannel processes queued events and collects pending flush signals.
func (wk *Worker) drainChannel(ctx context.Context) []chan struct{} {
	var flushes []chan struct{}

	for {
		ev, ok := wk.nextQueuedEvent()
		if !ok {
			return flushes
		}

		flushes = wk.appendFlush(ctx, flushes, ev)
	}
}

// appendFlush collects a flush signal or processes a regular event.
func (wk *Worker) appendFlush(ctx context.Context, flushes []chan struct{}, queued *QueuedLogEvent) []chan struct{} {
	if flushCh := queuedFlushChannel(queued); flushCh != nil {
		return append(flushes, flushCh)
	}

	wk.processQueuedEvent(ctx, queued)

	return flushes
}

// queuedFlushChannel returns the flush signal for a control event, if present.
func queuedFlushChannel(queued *QueuedLogEvent) chan struct{} {
	if queued == nil || queued.event == nil {
		return nil
	}

	return queued.event.flushCh
}

// closeFlushChannels releases callers waiting for drained flush events.
func closeFlushChannels(flushes []chan struct{}) {
	for _, flushCh := range flushes {
		close(flushCh)
	}
}

// invokeExit invokes the currently configured exit function.
func (wk *Worker) invokeExit(code int) {
	if exitFunc := wk.ExitFunc(); exitFunc != nil {
		exitFunc(code)
	}
}
