package config

import "errors"

var (
	ErrNilConfig   = errors.New("postgres config cannot be nil")
	ErrMissingHost = errors.New("postgres host is required")
	ErrInvalidPort = errors.New("postgres port must be between 1 and 65535")
	ErrInvalidSSL  = errors.New("postgres ssl mode is invalid")
	ErrInvalidPool = errors.New("postgres pool limits are invalid")
	ErrInvalidTime = errors.New("postgres timeouts cannot be negative")
)
