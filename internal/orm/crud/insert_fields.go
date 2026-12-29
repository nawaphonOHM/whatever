package crud

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

type insertFieldsResult struct {
	columns   []string
	args      []any
	returning []string
}

func insertFields[T contracts.TypedTable](input insertInput, metadata *table.Metadata[T],
	dialect contracts.Dialect,
) insertFieldsResult {
	flavor := dialect.Flavor()
	result := insertFieldsResult{
		columns:   make([]string, 0, input.mapping.Len()),
		args:      make([]any, 0, len(input.values)),
		returning: make([]string, 0, input.mapping.Len()),
	}
	for index := 0; index < input.mapping.Len(); index++ {
		column := input.mapping.ColumnAt(index)
		result.append(column, input.values[index], metadata.ColumnSpec(index), flavor)
	}
	return result
}

func (r *insertFieldsResult) append(column string, value any, spec contracts.ColumnSpec,
	flavor sqlbuilder.Flavor,
) {
	if omitGeneratedValue(value, spec) {
		r.returning = append(r.returning, column)
		return
	}
	r.columns = append(r.columns, flavor.Quote(column))
	r.args = append(r.args, value)
}

func omitGeneratedValue(value any, spec contracts.ColumnSpec) bool {
	if spec.Identity == contracts.IdentityAlways {
		return true
	}
	return shouldOmitZeroValue(value, spec)
}

func shouldOmitZeroValue(value any, spec contracts.ColumnSpec) bool {
	if spec.Identity != contracts.IdentityByDefault && spec.Default == "" {
		return false
	}
	return isZero(value)
}

func quotedInsertColumns(flavor sqlbuilder.Flavor, columns []string) []string {
	quoted := make([]string, 0, len(columns))
	for _, column := range columns {
		quoted = append(quoted, flavor.Quote(column))
	}
	return quoted
}

func isZero(value any) bool {
	if value == nil {
		return true
	}
	return reflect.ValueOf(value).IsZero()
}
