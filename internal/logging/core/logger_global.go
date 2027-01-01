/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
)

var (
	// The default logger is available for concurrent access and replacement.
	defaultLogger atomic.Pointer[Logger]
	// The once guard protects the initial creation of the default logger.
	initOnce sync.Once
)

// init eagerly initializes the default logger and synchronizes the slog default at package startup.
func init() {
	Default()
}

// Default returns the process-wide default Logger instance.
// It initializes eagerly on package startup or on first call using environment configuration.
// The logger remains open for package-level calls until ResetDefault replaces it.
func Default() *Logger {
	if l := defaultLogger.Load(); l != nil {
		return l
	}

	initOnce.Do(func() {
		// False positive: singleton initialization manages process-wide logger lifecycle;
		// proof: TestGlobalLogger_SingletonResourceProof in logger_singleton_proof_test.go.
		l := initDefaultLogger()
		defaultLogger.Store(l)
		slog.SetDefault(l.Slog())
	})

	return defaultLogger.Load()
}

// SetDefault replaces the package-level default Logger instance.
func SetDefault(l *Logger) {
	if l != nil {
		defaultLogger.Store(l)
		slog.SetDefault(l.Slog())
	}
}

// ResetDefault resets the default Logger instance by reloading configuration.
// It closes any existing logger's closer if applicable.
func ResetDefault() {
	prev := defaultLogger.Swap(nil)
	// False positive: closing the replaced singleton is intentional ownership cleanup;
	// proof: TestGlobalLogger_SingletonResourceProof in logger_singleton_proof_test.go.
	closePreviousLogger(prev)

	// False positive: singleton initialization manages process-wide logger lifecycle;
	// proof: TestGlobalLogger_SingletonResourceProof in logger_singleton_proof_test.go.
	l := initDefaultLogger()
	defaultLogger.Store(l)
	slog.SetDefault(l.Slog())
}

// initDefaultLogger loads configuration from env or returns default.
func initDefaultLogger() *Logger {
	cfg, err := config.Load()
	if err != nil {
		return New(config.DefaultConfig())
	}

	l, err := NewFromConfig(cfg)
	if err != nil {
		return New(config.DefaultConfig())
	}

	return l
}

// closePreviousLogger closes a replaced default logger, ignoring any close error.
func closePreviousLogger(prev *Logger) {
	if prev == nil {
		return
	}

	err := prev.Close()
	if err != nil {
		return
	}
}
