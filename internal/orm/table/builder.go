// This is the text that must appear at the top of source files.

package table

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// Builder collects table options before validating and constructing metadata.
	Builder[T contracts.TypedTable] struct {
		instance           T
		uniqueKeys         map[contracts.IndexName][]string
		indexes            map[contracts.IndexName][]string
		indexOptions       map[contracts.IndexName]contracts.IndexOptions
		named              map[contracts.SqlFunctionName]namedFunctions
		primaryKeys        []string
		primaryKeyName     string
		identities         map[string]contracts.IdentityKind
		columnTypes        map[string]string
		defaults           map[string]string
		columnComments     map[string]string
		constraintComments map[string]string
		checkConstraints   map[string]string
		comment            string
		notNulls           []string
		checks             []contracts.Check
	}

	// namedFunctions holds the operations registered under one name.
	namedFunctions struct {
		query    contracts.Query
		update   contracts.Update
		deleteFn contracts.Delete
		insert   contracts.Insert
	}
)

// NewBuilder creates a builder for a typed table instance.
func NewBuilder[T contracts.TypedTable](instance T) *Builder[T] {
	return &Builder[T]{
		instance:           instance,
		uniqueKeys:         make(map[contracts.IndexName][]string),
		indexes:            make(map[contracts.IndexName][]string),
		indexOptions:       make(map[contracts.IndexName]contracts.IndexOptions),
		named:              make(map[contracts.SqlFunctionName]namedFunctions),
		identities:         make(map[string]contracts.IdentityKind),
		columnTypes:        make(map[string]string),
		defaults:           make(map[string]string),
		columnComments:     make(map[string]string),
		constraintComments: make(map[string]string),
		checkConstraints:   make(map[string]string),
	}
}

// NotNull marks the named fields as non-nullable.
func (b *Builder[T]) NotNull(fields ...string) *Builder[T] {
	b.notNulls = append(b.notNulls, fields...)
	return b
}

// Check registers a non-nil runtime check for the mapped fields.
func (b *Builder[T]) Check(check contracts.Check) *Builder[T] {
	if check != nil {
		b.checks = append(b.checks, check)
	}

	return b
}
