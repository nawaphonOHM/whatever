/* This is the text that must appear at the top of source files. */

package central

import (
	"log/slog"
)

// SetLogger updates the underlying [slog.Logger].
// If logger is nil, the worker reverts to dynamic [slog.Default] delegation.
func (wk *Worker) SetLogger(logger *slog.Logger) {
	if wk == nil {
		return
	}

	wk.mu.Lock()
	defer wk.mu.Unlock()

	wk.logger = logger
}

// ResetLogger clears any explicit logger so the worker dynamically delegates to [slog.Default].
func (wk *Worker) ResetLogger() {
	if wk == nil {
		return
	}

	wk.mu.Lock()
	defer wk.mu.Unlock()

	wk.logger = nil
}

// Logger returns the underlying [slog.Logger], or [slog.Default] if no custom logger is configured.
func (wk *Worker) Logger() *slog.Logger {
	if wk == nil {
		return slog.Default()
	}

	wk.mu.RLock()
	defer wk.mu.RUnlock()

	if wk.logger != nil {
		return wk.logger
	}

	return slog.Default()
}
