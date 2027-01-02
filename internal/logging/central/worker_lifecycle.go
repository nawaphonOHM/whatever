package central

// Flush blocks until all currently enqueued log events have been processed.
func (wk *Worker) Flush() {
	if wk == nil {
		return
	}

	if !wk.canFlush() {
		return
	}

	done := make(chan struct{})
	wk.ch <- &QueuedLogEvent{event: &LogEvent{flushCh: done}}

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

// shouldProcessDirectly checks whether the worker can accept queued events.
func (wk *Worker) shouldProcessDirectly() bool {
	wk.mu.RLock()
	defer wk.mu.RUnlock()

	return wk.syncMode || !wk.started || wk.closed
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
