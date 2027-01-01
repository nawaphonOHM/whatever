// This is the text that must appear at the top of source files.

package schema

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

type (
	// qualifiedSchemaRecord supplies a schema-qualified table with a composite key.
	qualifiedSchemaRecord struct {
		Principal string `db:"principal"`
		Year      int    `db:"year"`
		Month     int    `db:"month"`
	}
)

// GetTableNameFor returns the fixture's schema-qualified table name.
func (*qualifiedSchemaRecord) GetTableNameFor(reflect.Type) string { return "main.loans" }

func TestBuildCreatesQualifiedCompositeTableWithTypeOverride(t *testing.T) {
	metadata, err := table.NewBuilder(&qualifiedSchemaRecord{}).
		PrimaryKey("Year", "Month").PrimaryKeyName("loan_pk").
		ColumnType("Principal", "MONEY").Default("Principal", "'0'").Build()
	require.NoError(t, err)

	statements, err := NewCreateTableBuilder(metadata, schemaDialect{}).Build()
	require.NoError(t, err)
	require.Equal(t, []string{
		`CREATE SCHEMA IF NOT EXISTS "main"`,
		`CREATE TABLE IF NOT EXISTS "main"."loans" ("principal" MONEY DEFAULT '0', "year" BIGINT NOT NULL, ` +
			`"month" BIGINT NOT NULL, CONSTRAINT "loan_pk" PRIMARY KEY ("year", "month"))`,
	}, statements)
}
