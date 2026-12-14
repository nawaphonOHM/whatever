package crud

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

func buildDelete[T contracts.TypedTable](
	metadata *table.Metadata[T], dialect contracts.Dialect, key any,
) (string, []any, error) {
	primaryKey := metadata.PrimaryKey()
	column, err := fieldmap.Column(primaryKey)
	if err != nil {
		return "", nil, err
	}
	flavor := dialect.Flavor()
	builder := flavor.NewDeleteBuilder().DeleteFrom(flavor.Quote(metadata.TableName()))
	builder.Where(builder.E(flavor.Quote(column), key))
	query, args := builder.BuildWithFlavor(flavor)
	return query, args, nil
}
