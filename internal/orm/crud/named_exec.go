package crud

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

func (r *Repository[T]) namedDelete(name contracts.SqlFunctionName, params ...any) (string, []any, error) {
	fn, ok := r.metadata.Delete(name)
	if !ok || fn == nil {
		return "", nil, contracts.ErrUnknownFunction
	}
	flavor := r.dialect.Flavor()
	builder := flavor.NewDeleteBuilder().DeleteFrom(quoteTable(flavor, r.metadata.QualifiedName()))
	sql, args := fn(builder, params...)
	return sql, args, nil
}

func (r *Repository[T]) namedInsert(name contracts.SqlFunctionName, params ...any) (string, []any, error) {
	fn, ok := r.metadata.Insert(name)
	if !ok || fn == nil {
		return "", nil, contracts.ErrUnknownFunction
	}
	flavor := r.dialect.Flavor()
	builder := flavor.NewInsertBuilder().InsertInto(quoteTable(flavor, r.metadata.QualifiedName()))
	sql, args := fn(builder, params...)
	return sql, args, nil
}
