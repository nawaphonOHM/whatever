package table

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

type Builder[T contracts.TypedTable] struct {
	instance   T
	uniqueKeys map[contracts.IndexName][]string
	indexes    map[contracts.IndexName][]string
	named      map[contracts.SqlFunctionName]namedFunctions
	primaryKey string
	notNulls   []string
	checks     []contracts.Check
}

type namedFunctions struct {
	query  contracts.Query
	update contracts.Update
	delete contracts.Delete
	insert contracts.Insert
}

func NewBuilder[T contracts.TypedTable](instance T) *Builder[T] {
	return &Builder[T]{
		instance:   instance,
		uniqueKeys: make(map[contracts.IndexName][]string),
		indexes:    make(map[contracts.IndexName][]string),
		named:      make(map[contracts.SqlFunctionName]namedFunctions),
	}
}

func (b *Builder[T]) PrimaryKey(field string) *Builder[T] {
	b.primaryKey = field
	return b
}

func (b *Builder[T]) NotNull(fields ...string) *Builder[T] {
	b.notNulls = append(b.notNulls, fields...)
	return b
}

func (b *Builder[T]) Check(check contracts.Check) *Builder[T] {
	if check != nil {
		b.checks = append(b.checks, check)
	}
	return b
}
