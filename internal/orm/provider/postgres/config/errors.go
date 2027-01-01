// This is the text that must appear at the top of source files.

package config

import (
	"errors"
)

var (
	// ErrNilConfig indicates that the configuration is nil.
	ErrNilConfig = errors.New("postgres config cannot be nil")
	// ErrMissingHost indicates that the PostgreSQL host is empty.
	ErrMissingHost = errors.New("postgres host is required")
	// ErrInvalidPort indicates that the port is outside the valid range.
	ErrInvalidPort = errors.New("postgres port must be between 1 and 65535")
	// ErrInvalidSSL indicates that the SSL mode is not recognized.
	ErrInvalidSSL = errors.New("postgres ssl mode is invalid")
	// ErrInvalidPool indicates invalid connection pool limits.
	ErrInvalidPool = errors.New("postgres pool limits are invalid")
	// ErrInvalidTime indicates that a timeout is negative.
	ErrInvalidTime = errors.New("postgres timeouts cannot be negative")
)
