package schema

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

type featureSchemaRecord struct {
	ID    int `db:"id"`
	Value int `db:"value"`
}

func (*featureSchemaRecord) GetTableNameFor(reflect.Type) string { return "main.feature_records" }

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
