package table

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

func (b *Builder[T]) Unique(name contracts.IndexName, fields ...string) *Builder[T] {
	return b.IndexWith(name, contracts.IndexOptions{Unique: true}, fields...)
}

func (b *Builder[T]) Index(name contracts.IndexName, fields ...string) *Builder[T] {
	return b.IndexWith(name, contracts.IndexOptions{}, fields...)
}

func (b *Builder[T]) IndexWith(name contracts.IndexName, options contracts.IndexOptions, fields ...string) *Builder[T] {
	fieldNames := append([]string(nil), fields...)
	if options.Unique {
		b.uniqueKeys[name] = append([]string(nil), fieldNames...)
		delete(b.indexes, name)
	} else {
		b.indexes[name] = fieldNames
		delete(b.uniqueKeys, name)
	}
	b.indexOptions[name] = options
	return b
}
