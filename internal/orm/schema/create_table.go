package schema

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

type CreateTableBuilder[T contracts.TypedTable] struct {
	metadata *table.Metadata[T]
	dialect  contracts.Dialect
}

func NewCreateTableBuilder[T contracts.TypedTable](
	metadata *table.Metadata[T], dialect contracts.Dialect,
) *CreateTableBuilder[T] {
	return &CreateTableBuilder[T]{metadata: metadata, dialect: dialect}
}

func (b *CreateTableBuilder[T]) Build() ([]string, error) {
	if err := b.validate(); err != nil {
		return nil, err
	}
	return buildSchemaStatements(b.metadata, b.dialect)
}

func (b *CreateTableBuilder[T]) validate() error {
	if b.metadata == nil {
		return contracts.ErrInvalidInstance
	}
	if b.dialect == nil {
		return contracts.ErrInvalidDialect
	}
	return nil
}

func buildSchemaStatements[T contracts.TypedTable](
	metadata *table.Metadata[T], dialect contracts.Dialect,
) ([]string, error) {
	tableSQL, err := createTableSQL(metadata, dialect)
	if err != nil {
		return nil, err
	}
	indexes, err := createIndexes(metadata, dialect)
	if err != nil {
		return nil, err
	}
	return append([]string{tableSQL}, indexes...), nil
}

func createTableSQL[T contracts.TypedTable](
	metadata *table.Metadata[T], dialect contracts.Dialect,
) (string, error) {
	builder := sqlbuilder.CreateTable(dialect.Flavor().Quote(metadata.TableName())).IfNotExists()
	builder.SetFlavor(dialect.Flavor())
	definitions, err := columnDefinitions(metadata, dialect)
	if err != nil {
		return "", err
	}
	for _, definition := range definitions {
		builder.Define(definition)
	}
	query, _ := builder.BuildWithFlavor(dialect.Flavor())
	return query, nil
}
