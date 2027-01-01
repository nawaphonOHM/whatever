/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"io"
	"log/slog"
	"os"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
)

// NewFromConfig creates a new Logger configured from the provided Config.
// If cfg is nil, default configuration is used.
func NewFromConfig(cfg *config.Config) (*Logger, error) {
	targetCfg := cfg
	if targetCfg == nil {
		targetCfg = config.DefaultConfig()
	}

	out, err := targetCfg.ResolveOutput()
	if err != nil {
		return nil, err
	}

	return newConfiguredLogger(targetCfg, out), nil
}

// New creates a new Logger from optional config.Config pointer.
// If no config is provided or error occurs, it falls back to defaults.
func New(cfgs ...*config.Config) *Logger {
	l, err := NewFromConfig(resolveConfig(cfgs))
	if err != nil {
		return newFallbackLogger()
	}

	return l
}

// resolveExitFunc selects a non-nil exit function or defaults to [os.Exit].
func resolveExitFunc(fn func(int)) func(int) {
	if fn != nil {
		return fn
	}

	return os.Exit
}

// newConfiguredLogger starts a worker and retains a closer for non-special output streams.
func newConfiguredLogger(cfg *config.Config, out io.Writer) *Logger {
	handler := BuildHandler(cfg, out, nil)
	slogL := slog.New(handler)
	worker := central.New(slogL, central.DefaultBufferSize, os.Exit)
	worker.Start()

	return &Logger{
		Logger:   slogL,
		handler:  handler,
		exitFunc: os.Exit,
		closer:   isCloserStream(out),
		worker:   worker,
	}
}

// newFallbackLogger starts a logger with the default configuration and stdout output.
func newFallbackLogger() *Logger {
	handler := BuildHandler(config.DefaultConfig(), os.Stdout, nil)
	slogL := slog.New(handler)
	worker := central.New(slogL, central.DefaultBufferSize, os.Exit)
	worker.Start()

	return &Logger{
		Logger:   slogL,
		handler:  handler,
		exitFunc: os.Exit,
		worker:   worker,
	}
}

// resolveConfig uses the first configuration if non-nil, otherwise the defaults.
func resolveConfig(cfgs []*config.Config) *config.Config {
	if len(cfgs) > 0 && cfgs[0] != nil {
		return cfgs[0]
	}

	return config.DefaultConfig()
}
