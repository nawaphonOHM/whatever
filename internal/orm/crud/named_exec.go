package crud

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

func (r *Repository[T]) namedDelete(name contracts.SqlFunctionName, params ...any) (string, []any, error) {
	fn, ok := r.metadata.Delete(name)
	if !ok || fn == nil {
		return "", nil, contracts.ErrUnknownFunction
	}
	builder := r.dialect.Flavor().NewDeleteBuilder().DeleteFrom(r.dialect.Flavor().Quote(r.metadata.TableName()))
	sql, args := fn(builder, params...)
	return sql, args, nil
}

func (r *Repository[T]) namedInsert(name contracts.SqlFunctionName, params ...any) (string, []any, error) {
	fn, ok := r.metadata.Insert(name)
	if !ok || fn == nil {
		return "", nil, contracts.ErrUnknownFunction
	}
	builder := r.dialect.Flavor().NewInsertBuilder().InsertInto(r.dialect.Flavor().Quote(r.metadata.TableName()))
	sql, args := fn(builder, params...)
	return sql, args, nil
}
