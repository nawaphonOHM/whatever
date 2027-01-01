// This is the text that must appear at the top of source files.

package schema

import (
	"reflect"
	"testing"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

type (
	// featureSchemaRecord supplies fields for check, index, and comment DDL tests.
	featureSchemaRecord struct {
		ID    int `db:"id"`
		Value int `db:"value"`
	}
	// qualifiedMetadata overrides the qualified name returned by table metadata.
	qualifiedMetadata struct {
		contracts.TableSchema
		name contracts.QualifiedName
	}
)

// GetTableNameFor returns the fixture's schema-qualified table name.
func (*featureSchemaRecord) GetTableNameFor(reflect.Type) string { return "main.feature_records" }

// QualifiedName returns the overridden name used by quoting tests.
func (m qualifiedMetadata) QualifiedName() contracts.QualifiedName { return m.name }

func TestBuildEmitsChecksIndexesAndEscapedComments(t *testing.T) {
	metadata, err := table.NewBuilder(&featureSchemaRecord{}).
		PrimaryKey("ID").PrimaryKeyName("feature_pk").Identity("ID", contracts.IdentityAlways).
		CheckConstraint("valid_value", "value > 0").
		IndexWith("ix_value_hash", contracts.IndexOptions{Method: "HASH", Where: "value > 0"}, "Value").
		Comment("it's a table").ColumnComment("Value", "it's a value").
		ConstraintComment("valid_value", "it's positive").ConstraintComment("feature_pk", "primary's key").
		Build()
	require.NoError(t, err)

	statements, err := NewCreateTableBuilder(metadata, schemaDialect{}).Build()
	require.NoError(t, err)
	require.Equal(t, []string{
		`CREATE SCHEMA IF NOT EXISTS "main"`,
		`CREATE TABLE IF NOT EXISTS "main"."feature_records" (` +
			`"id" BIGINT NOT NULL GENERATED ALWAYS AS IDENTITY, "value" BIGINT, ` +
			`CONSTRAINT "feature_pk" PRIMARY KEY ("id"), CONSTRAINT "valid_value" CHECK (value > 0))`,
		`CREATE INDEX IF NOT EXISTS "ix_value_hash" ON "main"."feature_records" USING hash ("value") WHERE value > 0`,
		`COMMENT ON TABLE "main"."feature_records" IS 'it''s a table'`,
		`COMMENT ON COLUMN "main"."feature_records"."value" IS 'it''s a value'`,
		`COMMENT ON CONSTRAINT "valid_value" ON "main"."feature_records" IS 'it''s positive'`,
		`COMMENT ON CONSTRAINT "feature_pk" ON "main"."feature_records" IS 'primary''s key'`,
	}, statements)
}

func TestCheckConstraintSQLPreservesTrustedExpression(t *testing.T) {
	const expression = "value > 0 AND value < COALESCE(NULLIF(100, 0), 200)"

	metadata, err := table.NewBuilder(&featureSchemaRecord{}).
		PrimaryKey("ID").CheckConstraint("valid_value", expression).Build()
	require.NoError(t, err)

	checks := metadata.CheckConstraints()
	require.Len(t, checks, 1)
	require.Equal(t, `ALTER TABLE "main"."feature_records" ADD CONSTRAINT "valid_value" CHECK (`+expression+`)`,
		AddCheckConstraintSQL(metadata, checks[0], sqlbuilder.PostgreSQL))

	statements, err := NewCreateTableBuilder(metadata, schemaDialect{}).Build()
	require.NoError(t, err)
	require.Contains(t, statements[1], `CONSTRAINT "valid_value" CHECK (`+expression+`)`)
}

func TestAddCheckConstraintSQLQuotesIdentifiers(t *testing.T) {
	metadata, err := table.NewBuilder(&featureSchemaRecord{}).PrimaryKey("ID").Build()
	require.NoError(t, err)

	qualified := qualifiedMetadata{TableSchema: metadata, name: contracts.QualifiedName{
		Schema: `main"; DROP SCHEMA main; --`, Table: `records"; DROP TABLE records; --`,
	}}
	check := contracts.CheckSpec{Name: `valid"; DROP TABLE records; --`, Expr: "value > 0"}
	require.Equal(t, `ALTER TABLE "main""; DROP SCHEMA main; --"."records""; DROP TABLE records; --"`+
		` ADD CONSTRAINT "valid""; DROP TABLE records; --" CHECK (value > 0)`,
		AddCheckConstraintSQL(qualified, check, sqlbuilder.PostgreSQL))
}
