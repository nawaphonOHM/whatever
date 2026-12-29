package schema

import (
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func commentStatements(metadata contracts.TableSchema, dialect contracts.Dialect) ([]string, error) {
	statements := tableComment(metadata, dialect)
	columns, err := columnComments(metadata, dialect)
	if err != nil {
		return nil, err
	}
	statements = append(statements, columns...)
	return appendConstraintComments(statements, metadata, dialect), nil
}

func tableComment(metadata contracts.TableSchema, dialect contracts.Dialect) []string {
	if metadata.Comment() == "" {
		return nil
	}
	return []string{TableCommentSQL(metadata, dialect, metadata.Comment())}
}

func TableCommentSQL(metadata contracts.TableSchema, dialect contracts.Dialect, comment string) string {
	return fmt.Sprintf("COMMENT ON TABLE %s IS %s",
		quoteQualifiedName(dialect.Flavor(), metadata.QualifiedName()), dialect.QuoteLiteral(comment))
}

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

func appendConstraintComments(statements []string, metadata contracts.TableSchema,
	dialect contracts.Dialect,
) []string {
	result := append([]string(nil), statements...)
	return append(result, constraintCommentStatements(metadata, dialect)...)
}

func constraintCommentStatements(metadata contracts.TableSchema, dialect contracts.Dialect) []string {
	statements := checkCommentStatements(metadata, dialect)
	return append(statements, primaryKeyCommentStatements(metadata, dialect)...)
}

func checkCommentStatements(metadata contracts.TableSchema, dialect contracts.Dialect) []string {
	statements := make([]string, 0)
	for _, check := range metadata.CheckConstraints() {
		if check.Comment != "" {
			statements = append(statements, ConstraintCommentSQL(metadata, dialect, check.Name, check.Comment))
		}
	}
	return statements
}

func primaryKeyCommentStatements(metadata contracts.TableSchema, dialect contracts.Dialect) []string {
	if metadata.PrimaryKeyComment() != "" {
		statement := ConstraintCommentSQL(metadata, dialect, metadata.PrimaryKeyName(), metadata.PrimaryKeyComment())
		return []string{statement}
	}
	return nil
}

func ColumnCommentSQL(metadata contracts.TableSchema, column string, dialect contracts.Dialect, comment string) string {
	flavor := dialect.Flavor()
	return fmt.Sprintf("COMMENT ON COLUMN %s.%s IS %s",
		quoteQualifiedName(flavor, metadata.QualifiedName()), flavor.Quote(column), dialect.QuoteLiteral(comment))
}

func ConstraintCommentSQL(metadata contracts.TableSchema, dialect contracts.Dialect,
	name, comment string,
) string {
	flavor := dialect.Flavor()
	return fmt.Sprintf("COMMENT ON CONSTRAINT %s ON %s IS %s", flavor.Quote(name),
		quoteQualifiedName(flavor, metadata.QualifiedName()), dialect.QuoteLiteral(comment))
}
