/*
This is the text that must appear at the top of source files.
*/

package config

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// resolveStderrOrDiscard resolves non-stdout standard destinations.
func resolveStderrOrDiscard(norm string) (io.Writer, bool) {
	if norm == OutputStderr {
		return os.Stderr, true
	}

	if norm == OutputDiscard {
		return io.Discard, true
	}

	return nil, false
}

// resolveStandardOutput resolves standard destinations, defaulting to stdout.
func resolveStandardOutput(norm string) (io.Writer, bool) {
	if norm == "" || norm == OutputStdout {
		return os.Stdout, true
	}

	return resolveStderrOrDiscard(norm)
}

// openOutputFile opens a destination in append mode.
func openOutputFile(path string) (io.Writer, error) {
	f, err := os.OpenFile(filepath.Clean(path), os.O_CREATE|os.O_WRONLY|os.O_APPEND, defaultFilePerm)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to open file %q: %v", ErrInvalidOutput, path, err)
	}

	return f, nil
}

// ResolveOutput resolves the output destination to an [io.Writer].
// A file destination returns an *[os.File], which the caller must close.
func (cf *Config) ResolveOutput() (io.Writer, error) {
	if cf == nil {
		return nil, ErrNilConfig
	}

	norm := strings.ToLower(strings.TrimSpace(cf.Output))
	if out, ok := resolveStandardOutput(norm); ok {
		return out, nil
	}

	return openOutputFile(cf.Output)
}
