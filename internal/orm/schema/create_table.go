// This is the text that must appear at the top of source files.

package schema

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// CreateTableBuilder renders a table schema and its related DDL statements.
	CreateTableBuilder struct {
		metadata contracts.TableSchema
		dialect  contracts.Dialect
	}
)

// NewCreateTableBuilder associates table metadata with the SQL dialect to use.
func NewCreateTableBuilder(metadata contracts.TableSchema, dialect contracts.Dialect) *CreateTableBuilder {
	return &CreateTableBuilder{metadata: metadata, dialect: dialect}
}

// Build validates the inputs and returns the schema, table, index, and comment statements.
func (b *CreateTableBuilder) Build() ([]string, error) {
	err := b.validate()
	if err != nil {
		return nil, err
	}

	return buildSchemaStatements(b.metadata, b.dialect)
}

// buildSchemaStatements creates the table SQL before assembling related statements.
func buildSchemaStatements(metadata contracts.TableSchema, dialect contracts.Dialect) ([]string, error) {
	tableSQL, err := createTableSQL(metadata, dialect)
	if err != nil {
		return nil, err
	}

	return appendSchemaStatements(metadata, dialect, tableSQL)
}

// appendSchemaStatements places the optional schema before the table and related DDL.
func appendSchemaStatements(metadata contracts.TableSchema, dialect contracts.Dialect,
	tableSQL string,
) ([]string, error) {
	indexes, err := createIndexes(metadata, dialect)
	if err != nil {
		return nil, err
	}

	comments, err := commentStatements(metadata, dialect)
	if err != nil {
		return nil, err
	}

	statements := schemaStatement(metadata, dialect.Flavor())

	statements = append(statements, tableSQL)
	statements = append(statements, indexes...)

	return append(statements, comments...), nil
}

// createTableSQL renders the table definition using the dialect's SQL flavor.
func createTableSQL(metadata contracts.TableSchema, dialect contracts.Dialect) (string, error) {
	flavor := dialect.Flavor()
	builder := sqlbuilder.CreateTable(quoteQualifiedName(flavor, metadata.QualifiedName())).IfNotExists()
	builder.SetFlavor(flavor)

	err := defineTableColumns(builder, metadata, dialect, flavor)
	if err != nil {
		return "", err
	}

	query, _ := builder.BuildWithFlavor(flavor)

	return query, nil
}

// defineTableColumns adds columns, the primary key, and checks to the table builder.
func defineTableColumns(builder *sqlbuilder.CreateTableBuilder, metadata contracts.TableSchema,
	dialect contracts.Dialect, flavor sqlbuilder.Flavor,
) error {
	err := defineColumns(builder, metadata, dialect)
	if err != nil {
		return err
	}

	err = definePrimaryKey(builder, metadata, flavor)
	if err != nil {
		return err
	}

	return defineChecks(builder, metadata, flavor)
}

// defineColumns renders each mapped field and adds it to the table builder.
func defineColumns(builder *sqlbuilder.CreateTableBuilder, metadata contracts.TableSchema,
	dialect contracts.Dialect,
) error {
	definitions, err := columnDefinitions(metadata, dialect)
	if err != nil {
		return err
	}

	for _, definition := range definitions {
		builder.Define(definition)
	}

	return nil
}

// definePrimaryKey adds the rendered primary-key constraint to the table builder.
func definePrimaryKey(builder *sqlbuilder.CreateTableBuilder, metadata contracts.TableSchema,
	flavor sqlbuilder.Flavor,
) error {
	primaryKey, err := primaryKeyDefinition(metadata, flavor)
	if err != nil {
		return err
	}

	builder.Define(primaryKey)

	return nil
}
