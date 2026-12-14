package table

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

func (b *Builder[T]) Unique(name contracts.IndexName, fields ...string) *Builder[T] {
	b.uniqueKeys[name] = append([]string(nil), fields...)
	return b
}

func (b *Builder[T]) Index(name contracts.IndexName, fields ...string) *Builder[T] {
	b.indexes[name] = append([]string(nil), fields...)
	return b
}
