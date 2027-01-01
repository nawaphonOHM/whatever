// This is the text that must appear at the top of source files.

package table

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// PrimaryKey sets the ordered Go fields that make up the primary key.
func (b *Builder[T]) PrimaryKey(fields ...string) *Builder[T] {
	b.primaryKeys = append([]string(nil), fields...)
	return b
}

// PrimaryKeyName sets the SQL constraint name for the primary key.
func (b *Builder[T]) PrimaryKeyName(name string) *Builder[T] {
	b.primaryKeyName = name
	return b
}

// Identity configures identity generation for a named Go field.
func (b *Builder[T]) Identity(field string, kind contracts.IdentityKind) *Builder[T] {
	b.identities[field] = kind
	return b
}
