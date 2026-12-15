package contracts

import "github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"

// Provider combines the database executor, dialect, and schema inspector.
type Provider interface {
	// Executor returns the database statement executor.
	Executor() Executor
	// Dialect returns the provider's SQL dialect.
	Dialect() Dialect
	// Inspector returns the provider's live schema inspector.
	Inspector() catalog.Inspector
}
