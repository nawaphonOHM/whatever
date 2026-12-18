package table

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

func (b *Builder[T]) Query(name contracts.SqlFunctionName, query contracts.Query) *Builder[T] {
	functions := b.named[name]
	functions.query = query
	b.named[name] = functions
	return b
}

func (b *Builder[T]) Update(name contracts.SqlFunctionName, update contracts.Update) *Builder[T] {
	functions := b.named[name]
	functions.update = update
	b.named[name] = functions
	return b
}

func (b *Builder[T]) Delete(name contracts.SqlFunctionName, deleteFn contracts.Delete) *Builder[T] {
	functions := b.named[name]
	functions.delete = deleteFn
	b.named[name] = functions
	return b
}

func (b *Builder[T]) Insert(name contracts.SqlFunctionName, insert contracts.Insert) *Builder[T] {
	functions := b.named[name]
	functions.insert = insert
	b.named[name] = functions
	return b
}
