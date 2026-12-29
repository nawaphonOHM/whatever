package crud

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

func buildDelete[T contracts.TypedTable](metadata *table.Metadata[T], dialect contracts.Dialect,
	values []any,
) (string, []any, error) {
	flavor := dialect.Flavor()
	builder := flavor.NewDeleteBuilder().DeleteFrom(quoteTable(flavor, metadata.QualifiedName()))
	if err := addDeleteKeys(builder, metadata, flavor, values); err != nil {
		return "", nil, err
	}
	query, args := builder.BuildWithFlavor(flavor)
	return query, args, nil
}
