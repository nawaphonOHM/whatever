// This is the text that must appear at the top of source files.

package schema

import (
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// TableCommentSQL renders a table comment using the dialect's literal quoting.
func TableCommentSQL(metadata contracts.TableSchema, dialect contracts.Dialect, comment string) string {
	return fmt.Sprintf("COMMENT ON TABLE %s IS %s",
		quoteQualifiedName(dialect.Flavor(), metadata.QualifiedName()), dialect.QuoteLiteral(comment))
}

// ColumnCommentSQL renders a comment for a column of the qualified table.
func ColumnCommentSQL(metadata contracts.TableSchema, column string, dialect contracts.Dialect, comment string) string {
	flavor := dialect.Flavor()
	return fmt.Sprintf("COMMENT ON COLUMN %s.%s IS %s",
		quoteQualifiedName(flavor, metadata.QualifiedName()), flavor.Quote(column), dialect.QuoteLiteral(comment))
}

// ConstraintCommentSQL renders a comment for a named table constraint.
func ConstraintCommentSQL(metadata contracts.TableSchema, dialect contracts.Dialect,
	name, comment string,
) string {
	flavor := dialect.Flavor()
	return fmt.Sprintf("COMMENT ON CONSTRAINT %s ON %s IS %s", flavor.Quote(name),
		quoteQualifiedName(flavor, metadata.QualifiedName()), dialect.QuoteLiteral(comment))
}

// commentStatements renders table, column, and constraint comments in that order.
func commentStatements(metadata contracts.TableSchema, dialect contracts.Dialect) ([]string, error) {
	statements := tableComment(metadata, dialect)

	columns, err := columnComments(metadata, dialect)
	if err != nil {
		return nil, err
	}

	statements = append(statements, columns...)

	return appendConstraintComments(statements, metadata, dialect), nil
}

// tableComment returns a statement only when a table comment is present.
func tableComment(metadata contracts.TableSchema, dialect contracts.Dialect) []string {
	if metadata.Comment() == "" {
		return nil
	}

	return []string{TableCommentSQL(metadata, dialect, metadata.Comment())}
}

// columnComments renders comments for all mapped columns in field order.
func columnComments(metadata contracts.TableSchema, dialect contracts.Dialect) ([]string, error) {
	statements := make([]string, 0)
	for index := 0; index < metadata.FieldCount(); index++ {
		columnStatements, err := columnCommentStatements(metadata, index, dialect)
		if err != nil {
			return nil, err
		}

		statements = append(statements, columnStatements...)
	}

	return statements, nil
}

// columnCommentStatements renders the optional comment for one mapped column.
func columnCommentStatements(metadata contracts.TableSchema, index int,
	dialect contracts.Dialect,
) ([]string, error) {
	comment := metadata.ColumnSpec(index).Comment
	if comment == "" {
		return nil, nil
	}

	column, err := metadata.ColumnOf(metadata.FieldAt(index))
	if err != nil {
		return nil, err
	}

	return []string{ColumnCommentSQL(metadata, column, dialect, comment)}, nil
}

// appendConstraintComments copies the preceding statements and appends constraint comments.
func appendConstraintComments(statements []string, metadata contracts.TableSchema,
	dialect contracts.Dialect,
) []string {
	result := append([]string(nil), statements...)
	return append(result, constraintCommentStatements(metadata, dialect)...)
}

// constraintCommentStatements renders check comments followed by the primary-key comment.
func constraintCommentStatements(metadata contracts.TableSchema, dialect contracts.Dialect) []string {
	statements := checkCommentStatements(metadata, dialect)
	return append(statements, primaryKeyCommentStatements(metadata, dialect)...)
}

// checkCommentStatements renders comments for checks that have comment text.
func checkCommentStatements(metadata contracts.TableSchema, dialect contracts.Dialect) []string {
	statements := make([]string, 0)
	checks := metadata.CheckConstraints()
	for index := range checks {
		if checks[index].Comment != "" {
			statements = append(statements, ConstraintCommentSQL(metadata, dialect, checks[index].Name, checks[index].Comment))
		}
	}

	return statements
}

// primaryKeyCommentStatements renders the optional primary-key constraint comment.
func primaryKeyCommentStatements(metadata contracts.TableSchema, dialect contracts.Dialect) []string {
	if metadata.PrimaryKeyComment() != "" {
		statement := ConstraintCommentSQL(metadata, dialect, metadata.PrimaryKeyName(), metadata.PrimaryKeyComment())
		return []string{statement}
	}

	return nil
}
