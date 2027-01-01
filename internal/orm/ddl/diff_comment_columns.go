// This is the text that must appear at the top of source files.

package ddl

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
)

type (
	// columnCommentContext holds the inputs for comparing column comments.
	columnCommentContext struct {
		metadata contracts.TableSchema
		dialect  contracts.Dialect
		actual   map[string]catalog.ColumnInfo
	}
)

// columnCommentDrifts compares comments for declared columns present in the catalog.
func columnCommentDrifts(table contracts.TableSchema, info *catalog.TableInfo,
	dialect contracts.Dialect,
) ([]drift, error) {
	context := columnCommentContext{
		metadata: table, dialect: dialect, actual: columnsByName(info.Columns),
	}

	var drifts []drift

	for index := 0; index < table.FieldCount(); index++ {
		columnDrifts, err := context.columnDrift(index)
		if err != nil {
			return nil, err
		}

		drifts = append(drifts, columnDrifts...)
	}

	return drifts, nil
}

// columnDrift resolves a field and skips comment comparison if its column is absent.
func (comparison columnCommentContext) columnDrift(index int) ([]drift, error) {
	column, err := comparison.metadata.ColumnOf(comparison.metadata.FieldAt(index))
	if err != nil {
		return nil, err
	}

	actualColumn, exists := comparison.actual[column]
	if !exists {
		return nil, nil
	}

	return comparison.commentDrift(index, column, actualColumn.Comment), nil
}

// commentDrift describes a column comment mismatch and any available repair.
func (comparison columnCommentContext) commentDrift(index int, column, actual string) []drift {
	expected := comparison.metadata.ColumnSpec(index).Comment
	if actual == expected {
		return nil
	}

	statement := ""
	if expected != "" {
		statement = schema.ColumnCommentSQL(comparison.metadata, column, comparison.dialect, expected)
	}

	return []drift{commentMismatch(commentMismatchInput{
		table: comparison.metadata.TableName(), column: column,
		expected: expected, actual: actual, statement: statement,
	})}
}
