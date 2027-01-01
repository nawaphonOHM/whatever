// This is the text that must appear at the top of source files.

package crud

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// RunQuery executes a registered query with params and returns its records.
func (repo *Repository[T]) RunQuery(ctx context.Context, name contracts.SqlFunctionName, params ...any) ([]T, error) {
	query, err := repo.queryFunction(name)
	if err != nil {
		return nil, err
	}

	builder, err := selectBuilder(repo.metadata, repo.dialect)
	if err != nil {
		return nil, err
	}

	sql, args := query(builder, params...)

	return repo.scanRows(ctx, sql, args)
}

// queryFunction looks up a registered query by name.
func (repo *Repository[T]) queryFunction(name contracts.SqlFunctionName) (contracts.Query, error) {
	query, ok := repo.metadata.Query(name)
	if !ok || query == nil {
		return nil, contracts.ErrUnknownFunction
	}

	return query, nil
}

// RunExec executes a registered insert, update, or delete in a transaction and returns the affected count.
func (repo *Repository[T]) RunExec(ctx context.Context, name contracts.SqlFunctionName,
	kind contracts.SqlFunctionKind, params ...any,
) (int64, error) {

	if !validExecKind(kind) {
		return 0, contracts.ErrUnknownFunction
	}

	sql, args, err := repo.namedExecSQL(name, kind, params...)
	if err != nil {
		return 0, err
	}

	return repo.execWrite(ctx, sql, args...)
}

// validExecKind reports whether kind identifies a supported write operation.
func validExecKind(kind contracts.SqlFunctionKind) bool {
	return kind == contracts.FunctionUpdate || kind == contracts.FunctionDelete || kind == contracts.FunctionInsert
}

// namedExecSQL invokes the registered builder for a validated write kind.
func (repo *Repository[T]) namedExecSQL(name contracts.SqlFunctionName, kind contracts.SqlFunctionKind,
	params ...any,
) (string, []any, error) {

	if kind == contracts.FunctionUpdate {
		return repo.namedUpdate(name, params...)
	}

	if kind == contracts.FunctionDelete {
		return repo.namedDelete(name, params...)
	}

	return repo.namedInsert(name, params...)
}

// namedUpdate builds SQL using the registered update function and its parameters.
func (repo *Repository[T]) namedUpdate(name contracts.SqlFunctionName, params ...any) (string, []any, error) {
	fn, ok := repo.metadata.Update(name)
	if !ok || fn == nil {
		return "", nil, contracts.ErrUnknownFunction
	}

	flavor := repo.dialect.Flavor()
	builder := flavor.NewUpdateBuilder().Update(quoteTable(flavor, repo.metadata.QualifiedName()))
	sql, args := fn(builder, params...)

	return sql, args, nil
}
