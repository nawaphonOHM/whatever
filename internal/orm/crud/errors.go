package crud

import "errors"

var (
	ErrNilClient         = errors.New("orm client is nil")
	ErrNilMetadata       = errors.New("orm metadata is nil")
	ErrNilExecutor       = errors.New("orm executor is nil")
	ErrNilDialect        = errors.New("orm dialect is nil")
	ErrNoUpdatableFields = errors.New("orm record has no updatable fields")
)
