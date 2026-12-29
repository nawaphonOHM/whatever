package crud

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (r *Repository[T]) RunQuery(ctx context.Context, name contracts.SqlFunctionName, params ...any) ([]T, error) {
	query, err := r.queryFunction(name)
	if err != nil {
		return nil, err
	}
	builder, err := selectBuilder(r.metadata, r.dialect)
	if err != nil {
		return nil, err
	}
	sql, args := query(builder, params...)
	return r.scanRows(ctx, sql, args)
}

func (r *Repository[T]) queryFunction(name contracts.SqlFunctionName) (contracts.Query, error) {
	query, ok := r.metadata.Query(name)
	if !ok || query == nil {
		return nil, contracts.ErrUnknownFunction
	}
	return query, nil
}

func (r *Repository[T]) RunExec(ctx context.Context, name contracts.SqlFunctionName,
	kind contracts.SqlFunctionKind, params ...any,
) (int64, error) {
	if !validExecKind(kind) {
		return 0, contracts.ErrUnknownFunction
	}
	sql, args, err := r.namedExecSQL(name, kind, params...)
	if err != nil {
		return 0, err
	}
	return r.execWrite(ctx, sql, args...)
}

func validExecKind(kind contracts.SqlFunctionKind) bool {
	return kind == contracts.FunctionUpdate || kind == contracts.FunctionDelete || kind == contracts.FunctionInsert
}

func (r *Repository[T]) namedExecSQL(name contracts.SqlFunctionName, kind contracts.SqlFunctionKind,
	params ...any,
) (string, []any, error) {
	if kind == contracts.FunctionUpdate {
		return r.namedUpdate(name, params...)
	}
	if kind == contracts.FunctionDelete {
		return r.namedDelete(name, params...)
	}
	return r.namedInsert(name, params...)
}

func (r *Repository[T]) namedUpdate(name contracts.SqlFunctionName, params ...any) (string, []any, error) {
	fn, ok := r.metadata.Update(name)
	if !ok || fn == nil {
		return "", nil, contracts.ErrUnknownFunction
	}
	flavor := r.dialect.Flavor()
	builder := flavor.NewUpdateBuilder().Update(quoteTable(flavor, r.metadata.QualifiedName()))
	sql, args := fn(builder, params...)
	return sql, args, nil
}
