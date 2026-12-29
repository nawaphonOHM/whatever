package ddl

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
)

func diffComments(table contracts.TableSchema, info *catalog.TableInfo,
	dialect contracts.Dialect,
) ([]drift, error) {
	drifts := tableCommentDrift(table, info, dialect)
	columns, err := columnCommentDrifts(table, info, dialect)
	if err != nil {
		return nil, err
	}
	drifts = append(drifts, columns...)
	return appendConstraintCommentDrifts(table, info, dialect, drifts), nil
}

func tableCommentDrift(table contracts.TableSchema, info *catalog.TableInfo,
	dialect contracts.Dialect,
) []drift {
	if table.Comment() == info.Comment {
		return nil
	}
	statement := ""
	if table.Comment() != "" {
		statement = schema.TableCommentSQL(table, dialect, table.Comment())
	}
	return []drift{commentMismatch(commentMismatchInput{
		table: table.TableName(), expected: table.Comment(), actual: info.Comment, statement: statement,
	})}
}

type commentMismatchInput struct {
	table      string
	column     string
	constraint string
	expected   string
	actual     string
	statement  string
}

func commentMismatch(input commentMismatchInput) drift {
	return drift{
		kind: driftComment, table: input.table, column: input.column, constraint: input.constraint,
		comparison: driftComparison(input.expected, input.actual), validate: true,
		fixable: input.statement != "", statement: input.statement,
	}
}
