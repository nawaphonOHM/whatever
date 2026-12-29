package table

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

func (b *Builder[T]) PrimaryKey(fields ...string) *Builder[T] {
	b.primaryKeys = append([]string(nil), fields...)
	return b
}

func (b *Builder[T]) PrimaryKeyName(name string) *Builder[T] {
	b.primaryKeyName = name
	return b
}

func (b *Builder[T]) Identity(field string, kind contracts.IdentityKind) *Builder[T] {
	b.identities[field] = kind
	return b
}
