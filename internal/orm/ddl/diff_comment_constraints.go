// This is the text that must appear at the top of source files.

package ddl

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/schema"
)

// appendConstraintCommentDrifts compares check and primary-key comments.
func appendConstraintCommentDrifts(table contracts.TableSchema, info *catalog.TableInfo,
	dialect contracts.Dialect, drifts []drift,
) []drift {
	actual := checkComments(info.Checks)

	result := append([]drift(nil), drifts...)
	checks := table.CheckConstraints()
	for index := range checks {
		result = append(result, constraintCommentDrift(table, checks[index], actual[checks[index].Name], dialect)...)
	}

	return appendPrimaryKeyCommentDrift(table, info, dialect, result)
}

// constraintCommentDrift describes a check-constraint comment mismatch.
func constraintCommentDrift(table contracts.TableSchema, check contracts.CheckSpec,
	actual string, dialect contracts.Dialect,
) []drift {
	if check.Comment == actual {
		return nil
	}

	statement := constraintCommentStatement(table, check.Name, check.Comment, dialect)

	return []drift{commentMismatch(commentMismatchInput{
		table: table.TableName(), constraint: check.Name,
		expected: check.Comment, actual: actual, statement: statement,
	})}
}

// checkComments indexes inspected check comments by constraint name.
func checkComments(checks []catalog.CheckInfo) map[string]string {
	comments := make(map[string]string, len(checks))
	for index := range checks {
		comments[checks[index].Name] = checks[index].Comment
	}

	return comments
}

// appendPrimaryKeyCommentDrift reports a primary-key comment mismatch.
func appendPrimaryKeyCommentDrift(table contracts.TableSchema, info *catalog.TableInfo,
	dialect contracts.Dialect, drifts []drift,
) []drift {
	expected := table.PrimaryKeyComment()
	if expected == info.PrimaryKeyComment {
		return drifts
	}

	statement := constraintCommentStatement(table, table.PrimaryKeyName(), expected, dialect)

	return append(drifts, commentMismatch(commentMismatchInput{
		table: table.TableName(), constraint: table.PrimaryKeyName(),
		expected: expected, actual: info.PrimaryKeyComment, statement: statement,
	}))
}

// constraintCommentStatement builds SQL only when both constraint name and comment are present.
func constraintCommentStatement(table contracts.TableSchema, name, comment string, dialect contracts.Dialect) string {
	if comment == "" || name == "" {
		return ""
	}

	return schema.ConstraintCommentSQL(table, dialect, name, comment)
}
