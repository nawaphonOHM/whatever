// This is the text that must appear at the top of source files.

package crud

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

// addDeleteKeys adds primary key conditions to a delete builder.
func addDeleteKeys[T contracts.TypedTable](builder *sqlbuilder.DeleteBuilder,
	metadata *table.Metadata[T], flavor sqlbuilder.Flavor, values []any,
) error {

	conditions, err := whereKey(builder, metadata, flavor, values)
	if err != nil {
		return err
	}

	builder.Where(conditions...)

	return nil
}
