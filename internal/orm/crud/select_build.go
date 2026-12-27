package crud

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

func buildSelect[T contracts.TypedTable](
	metadata *table.Metadata[T], dialect contracts.Dialect, key *any,
) (string, []any, error) {
	builder, err := selectBuilder(metadata, dialect)
	if err != nil {
		return "", nil, err
	}
	if err := addKeyCondition(builder, metadata, dialect, key); err != nil {
		return "", nil, err
	}
	query, args := builder.BuildWithFlavor(dialect.Flavor())
	return query, args, nil
}

func addKeyCondition[T contracts.TypedTable](
	builder *sqlbuilder.SelectBuilder, metadata *table.Metadata[T], dialect contracts.Dialect, key *any,
) error {
	if key == nil {
		return nil
	}
	return addPrimaryKeyCondition(builder, metadata, dialect, *key)
}

func addPrimaryKeyCondition[T contracts.TypedTable](
	builder *sqlbuilder.SelectBuilder, metadata *table.Metadata[T], dialect contracts.Dialect, key any,
) error {
	builder.Where(builder.E(dialect.Flavor().Quote(metadata.PrimaryKeyColumn()), key))
	return nil
}

func selectBuilder[T contracts.TypedTable](
	metadata *table.Metadata[T], dialect contracts.Dialect,
) (*sqlbuilder.SelectBuilder, error) {
	columns := quotedColumns(metadata.Mapping(), dialect.Flavor())
	builder := dialect.Flavor().NewSelectBuilder()
	return builder.Select(columns...).From(dialect.Flavor().Quote(metadata.TableName())), nil
}

func quotedColumns(mapping *fieldmap.Mapping, flavor sqlbuilder.Flavor) []string {
	columns := make([]string, 0, mapping.Len())
	for index := 0; index < mapping.Len(); index++ {
		columns = append(columns, flavor.Quote(mapping.ColumnAt(index)))
	}
	return columns
}
