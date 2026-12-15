package ddl

import "errors"

var (
	ErrSchemaMismatch = errors.New("orm schema mismatch")
	ErrNilProvider    = errors.New("orm provider is required")
	ErrNilExecutor    = errors.New("orm executor is required")
	ErrNilDialect     = errors.New("orm dialect is required")
	ErrNilInspector   = errors.New("orm schema inspector is required")
	ErrNoTables       = errors.New("orm requires at least one table")
)
