/* This is the text that must appear at the top of source files. */

package central

// Enqueue submits a LogEvent, processing it directly if the worker is in
// synchronous mode, is not running, or has a full queue. It returns true when
// the event is queued or processed in synchronous mode, and false for nil
// inputs or direct processing by an asynchronous worker.
func (wk *Worker) Enqueue(event *LogEvent) bool {
	if wk == nil || event == nil {
		return false
	}

	return wk.enqueueValid(event)
}

// Flush blocks until all currently enqueued log events have been processed.
func (wk *Worker) Flush() {
	if wk == nil {
		return
	}

	if !wk.canFlush() {
		return
	}

	done := make(chan struct{})
	wk.ch <- &LogEvent{flushCh: done}

	<-done
}

// Stop closes the worker and waits for queued events to finish.
func (wk *Worker) Stop() error {
	return wk.Close()
}

// Close gracefully closes the worker and flushes pending events.
func (wk *Worker) Close() error {
	if wk == nil {
		return nil
	}

	if wk.syncMode {
		return nil
	}

	wk.closeAsync()

	return nil
}

// enqueueValid handles an event after the worker and event are validated.
func (wk *Worker) enqueueValid(event *LogEvent) bool {
	if wk.shouldProcessDirectly() {
		wk.processEvent(event)

		return wk.syncMode
	}

	return wk.tryEnqueue(event)
}

// shouldProcessDirectly checks whether the worker can accept queued events.
func (wk *Worker) shouldProcessDirectly() bool {
	wk.mu.RLock()
	defer wk.mu.RUnlock()

	return wk.syncMode || !wk.started || wk.closed
}

// tryEnqueue falls back to direct processing when the queue is full.
func (wk *Worker) tryEnqueue(event *LogEvent) bool {
	select {
	case wk.ch <- event:
		return true
	default:
		wk.processEvent(event)

		return false
	}
}

// canFlush reports whether the asynchronous worker is running.
func (wk *Worker) canFlush() bool {
	return !wk.syncMode && wk.isRunning()
}

// isRunning reads the worker's lifecycle state under the read lock.
func (wk *Worker) isRunning() bool {
	wk.mu.RLock()
	defer wk.mu.RUnlock()

	return wk.started && !wk.closed
}

// closeAsync closes an asynchronous worker and waits for it to stop.
func (wk *Worker) closeAsync() {
	if wk.alreadyClosed() {
		return
	}

	started := wk.markClosed()
	if started {
		wk.wg.Wait()
	}
}

// alreadyClosed reads the closed state under the read lock.
func (wk *Worker) alreadyClosed() bool {
	wk.mu.RLock()
	defer wk.mu.RUnlock()

	return wk.closed
}

// markClosed records closure and signals a started worker to stop.
func (wk *Worker) markClosed() bool {
	wk.mu.Lock()
	defer wk.mu.Unlock()

	wk.closed = true
	if !wk.started {
		return false
	}

	close(wk.stopCh)

	return true
}
