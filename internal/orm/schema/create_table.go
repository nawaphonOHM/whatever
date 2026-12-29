package schema

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type CreateTableBuilder struct {
	metadata contracts.TableSchema
	dialect  contracts.Dialect
}

func NewCreateTableBuilder(metadata contracts.TableSchema, dialect contracts.Dialect) *CreateTableBuilder {
	return &CreateTableBuilder{metadata: metadata, dialect: dialect}
}

func (b *CreateTableBuilder) Build() ([]string, error) {
	if err := b.validate(); err != nil {
		return nil, err
	}
	return buildSchemaStatements(b.metadata, b.dialect)
}

func buildSchemaStatements(metadata contracts.TableSchema, dialect contracts.Dialect) ([]string, error) {
	tableSQL, err := createTableSQL(metadata, dialect)
	if err != nil {
		return nil, err
	}
	return appendSchemaStatements(metadata, dialect, tableSQL)
}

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

func createTableSQL(metadata contracts.TableSchema, dialect contracts.Dialect) (string, error) {
	flavor := dialect.Flavor()
	builder := sqlbuilder.CreateTable(quoteQualifiedName(flavor, metadata.QualifiedName())).IfNotExists()
	builder.SetFlavor(flavor)
	if err := defineTableColumns(builder, metadata, dialect, flavor); err != nil {
		return "", err
	}
	query, _ := builder.BuildWithFlavor(flavor)
	return query, nil
}

func defineTableColumns(builder *sqlbuilder.CreateTableBuilder, metadata contracts.TableSchema,
	dialect contracts.Dialect, flavor sqlbuilder.Flavor,
) error {
	if err := defineColumns(builder, metadata, dialect); err != nil {
		return err
	}
	if err := definePrimaryKey(builder, metadata, flavor); err != nil {
		return err
	}
	return defineChecks(builder, metadata, flavor)
}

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
