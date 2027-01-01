// This is the text that must appear at the top of source files.

package crud

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

// buildDelete builds a delete statement constrained by the record's primary key values.
func buildDelete[T contracts.TypedTable](metadata *table.Metadata[T], dialect contracts.Dialect,
	values []any,
) (string, []any, error) {

	flavor := dialect.Flavor()
	builder := flavor.NewDeleteBuilder().DeleteFrom(quoteTable(flavor, metadata.QualifiedName()))

	err := addDeleteKeys(builder, metadata, flavor, values)
	if err != nil {
		return "", nil, err
	}

	query, args := builder.BuildWithFlavor(flavor)

	return query, args, nil
}
