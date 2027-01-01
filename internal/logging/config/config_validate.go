/*
This is the text that must appear at the top of source files.
*/

package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// defaultFilePerm: This is the creation mode used for file destinations, before umask.
	defaultFilePerm = 0o600
)

// hasPathPrefix recognizes absolute and explicit relative paths.
func hasPathPrefix(path string) bool {
	return strings.HasPrefix(path, "/") ||
		strings.HasPrefix(path, "./") ||
		strings.HasPrefix(path, "../")
}

// hasPathSeparator recognizes Unix and Windows separators.
func hasPathSeparator(path string) bool {
	return strings.Contains(path, "/") || strings.Contains(path, "\\")
}

// hasLogExtension recognizes supported file extensions.
func hasLogExtension(norm string) bool {
	return strings.HasSuffix(norm, ".log") || strings.HasSuffix(norm, ".txt")
}

// isLikelyFilePath checks if the output string represents a file path.
func isLikelyFilePath(path string) bool {
	norm := strings.ToLower(path)
	if hasPathPrefix(path) {
		return true
	}

	if hasPathSeparator(path) {
		return true
	}

	return hasLogExtension(norm)
}

// isStandardOutput checks if output is a standard stream alias.
func isStandardOutput(norm string) bool {
	switch norm {
	case "", OutputStdout, OutputStderr, OutputDiscard:
		return true
	}

	return false
}

// checkOutputFile verifies that the target file path can be opened and closed.
func checkOutputFile(path string) error {
	f, err := os.OpenFile(filepath.Clean(path), os.O_CREATE|os.O_WRONLY|os.O_APPEND, defaultFilePerm)
	if err != nil {
		return fmt.Errorf("%w: failed to open file %q: %v", ErrInvalidOutput, path, err)
	}

	closeErr := f.Close()
	if closeErr != nil {
		return fmt.Errorf("%w: failed to close file %q: %v", ErrInvalidOutput, path, closeErr)
	}

	return nil
}

// validateOutput checks whether the output destination is valid.
func (cf *Config) validateOutput() error {
	norm := strings.ToLower(strings.TrimSpace(cf.Output))
	if isStandardOutput(norm) {
		return nil
	}

	if isLikelyFilePath(cf.Output) {
		return checkOutputFile(cf.Output)
	}

	return fmt.Errorf("%w: %q (supported: stdout, stderr, discard, or file path)", ErrInvalidOutput, cf.Output)
}

// validateFormat checks whether the configured format is supported.
func (cf *Config) validateFormat() error {
	_, err := ParseFormat(cf.Format)
	return err
}

// validateLevel checks whether the configured level is valid.
func (cf *Config) validateLevel() error {
	_, err := ParseLevel(cf.Level)
	return err
}

// validateFields checks output, format, and level in that order.
func (cf *Config) validateFields() error {
	err := cf.validateOutput()
	if err != nil {
		return err
	}

	err = cf.validateFormat()
	if err != nil {
		return err
	}

	return cf.validateLevel()
}

// Validate validates the configuration values. File destinations are opened
// in append mode and closed, creating the file if it does not exist.
func (cf *Config) Validate() error {
	if cf == nil {
		return ErrNilConfig
	}

	return cf.validateFields()
}
