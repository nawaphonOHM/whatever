// This is the text that must appear at the top of source files.

package ddl

import (
	"errors"
)

var (
	// ErrSchemaMismatch indicates that the inspected schema differs from the declared schema.
	ErrSchemaMismatch = errors.New("orm schema mismatch")
	// ErrNilProvider indicates that no provider was supplied.
	ErrNilProvider = errors.New("orm provider is required")
	// ErrNilExecutor indicates that the provider returned no executor.
	ErrNilExecutor = errors.New("orm executor is required")
	// ErrNilDialect indicates that the provider returned no dialect.
	ErrNilDialect = errors.New("orm dialect is required")
	// ErrNilInspector indicates that the provider returned no schema inspector.
	ErrNilInspector = errors.New("orm schema inspector is required")
	// ErrNoTables indicates that no table schemas were supplied.
	ErrNoTables = errors.New("orm requires at least one table")
)
