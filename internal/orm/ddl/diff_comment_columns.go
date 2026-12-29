package ddl

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
)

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

type columnCommentContext struct {
	metadata contracts.TableSchema
	dialect  contracts.Dialect
	actual   map[string]catalog.ColumnInfo
}

func (c columnCommentContext) columnDrift(index int) ([]drift, error) {
	column, err := c.metadata.ColumnOf(c.metadata.FieldAt(index))
	if err != nil {
		return nil, err
	}
	actualColumn, exists := c.actual[column]
	if !exists {
		return nil, nil
	}
	return c.commentDrift(index, column, actualColumn.Comment), nil
}

func (c columnCommentContext) commentDrift(index int, column, actual string) []drift {
	expected := c.metadata.ColumnSpec(index).Comment
	if actual == expected {
		return nil
	}
	statement := ""
	if expected != "" {
		statement = schema.ColumnCommentSQL(c.metadata, column, c.dialect, expected)
	}
	return []drift{commentMismatch(commentMismatchInput{
		table: c.metadata.TableName(), column: column,
		expected: expected, actual: actual, statement: statement,
	})}
}
