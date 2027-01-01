// This is the text that must appear at the top of source files.

package crud

import (
	"errors"
)

var (
	// ErrNilClient indicates a missing ORM client.
	ErrNilClient = errors.New("orm client is nil")
	// ErrNilMetadata indicates missing table metadata.
	ErrNilMetadata = errors.New("orm metadata is nil")
	// ErrNilExecutor indicates a missing executor.
	ErrNilExecutor = errors.New("orm executor is nil")
	// ErrNilDialect indicates a missing SQL dialect.
	ErrNilDialect = errors.New("orm dialect is nil")
	// ErrNoUpdatableFields indicates that a record has no fields to update.
	ErrNoUpdatableFields = errors.New("orm record has no updatable fields")
)
