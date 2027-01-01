// This is the text that must appear at the top of source files.

package crud

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

// whereKey builds equality conditions for nonzero primary key values.
func whereKey[T contracts.TypedTable](builder interface {
	E(column string, value any) string
}, metadata *table.Metadata[T],
	flavor sqlbuilder.Flavor, values []any,
) ([]string, error) {

	indexes := metadata.PrimaryKeyIndexes()
	conditions := make([]string, 0, len(indexes))
	for _, index := range indexes {
		if isZero(values[index]) {
			return nil, contracts.ErrEmptyPrimaryKey
		}

		column := flavor.Quote(metadata.Mapping().ColumnAt(index))

		conditions = append(conditions, builder.E(column, values[index]))
	}

	return conditions, nil
}
