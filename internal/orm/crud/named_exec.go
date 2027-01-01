// This is the text that must appear at the top of source files.

package crud

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// namedDelete builds SQL using the registered delete function and its parameters.
func (repo *Repository[T]) namedDelete(name contracts.SqlFunctionName, params ...any) (string, []any, error) {
	fn, ok := repo.metadata.Delete(name)
	if !ok || fn == nil {
		return "", nil, contracts.ErrUnknownFunction
	}

	flavor := repo.dialect.Flavor()
	builder := flavor.NewDeleteBuilder().DeleteFrom(quoteTable(flavor, repo.metadata.QualifiedName()))
	sql, args := fn(builder, params...)

	return sql, args, nil
}

// namedInsert builds SQL using the registered insert function and its parameters.
func (repo *Repository[T]) namedInsert(name contracts.SqlFunctionName, params ...any) (string, []any, error) {
	fn, ok := repo.metadata.Insert(name)
	if !ok || fn == nil {
		return "", nil, contracts.ErrUnknownFunction
	}

	flavor := repo.dialect.Flavor()
	builder := flavor.NewInsertBuilder().InsertInto(quoteTable(flavor, repo.metadata.QualifiedName()))
	sql, args := fn(builder, params...)

	return sql, args, nil
}
