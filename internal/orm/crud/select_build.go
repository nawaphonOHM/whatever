// This is the text that must appear at the top of source files.

package crud

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

// buildSelect builds a select statement, optionally constrained by primary key values.
func buildSelect[T contracts.TypedTable](
	metadata *table.Metadata[T], dialect contracts.Dialect, keyValues []any,
) (string, []any, error) {

	builder, err := selectBuilder(metadata, dialect)
	if err != nil {
		return "", nil, err
	}

	err = addKeyCondition(builder, metadata, dialect, keyValues)
	if err != nil {
		return "", nil, err
	}

	query, args := builder.BuildWithFlavor(dialect.Flavor())

	return query, args, nil
}

// addKeyCondition adds primary key predicates when keyValues is non-nil.
func addKeyCondition[T contracts.TypedTable](
	builder *sqlbuilder.SelectBuilder, metadata *table.Metadata[T], dialect contracts.Dialect, keyValues []any,
) error {

	if keyValues == nil {
		return nil
	}

	conditions, err := whereKey(builder, metadata, dialect.Flavor(), keyValues)
	if err != nil {
		return err
	}

	builder.Where(conditions...)

	return nil
}

// selectBuilder initializes a select builder with the mapped columns and table.
func selectBuilder[T contracts.TypedTable](
	metadata *table.Metadata[T], dialect contracts.Dialect,
) (*sqlbuilder.SelectBuilder, error) {

	columns := quotedColumns(metadata.Mapping(), dialect.Flavor())
	builder := dialect.Flavor().NewSelectBuilder()

	return builder.Select(columns...).From(quoteTable(dialect.Flavor(), metadata.QualifiedName())), nil
}

// quotedColumns returns all mapped column names quoted for the SQL flavor.
func quotedColumns(mapping *fieldmap.Mapping, flavor sqlbuilder.Flavor) []string {
	columns := make([]string, 0, mapping.Len())
	for index := range mapping.Len() {
		columns = append(columns, flavor.Quote(mapping.ColumnAt(index)))
	}

	return columns
}
