package crud

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

func buildDelete[T contracts.TypedTable](
	metadata *table.Metadata[T], dialect contracts.Dialect, key any,
) (string, []any, error) {
	flavor := dialect.Flavor()
	builder := flavor.NewDeleteBuilder().DeleteFrom(flavor.Quote(metadata.TableName()))
	builder.Where(builder.E(flavor.Quote(metadata.PrimaryKeyColumn()), key))
	query, args := builder.BuildWithFlavor(flavor)
	return query, args, nil
}
