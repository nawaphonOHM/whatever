// This is the text that must appear at the top of source files.

package schema

import (
	"testing"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

func TestDropTableSQLQuotesAndCascades(t *testing.T) {
	require.Equal(t, `DROP TABLE IF EXISTS "records" CASCADE`,
		DropTableSQL("records", sqlbuilder.PostgreSQL))
}

func TestAddColumnAndIndexStatements(t *testing.T) {
	metadata, err := table.NewBuilder(&schemaRecord{}).
		PrimaryKey("ID").NotNull("Name").Unique("uq_name", "Name").Index("ix_age", "Age").Build()
	require.NoError(t, err)

	statement, err := AddColumnSQL(metadata, metadata.Fields()[0], schemaDialect{})
	require.NoError(t, err)
	require.Equal(t, `ALTER TABLE "records" ADD COLUMN IF NOT EXISTS "name" TEXT`, statement)

	indexes, err := IndexStatements(metadata, schemaDialect{})
	require.NoError(t, err)
	require.Equal(t, map[contracts.IndexName]string{
		"uq_name": `CREATE UNIQUE INDEX IF NOT EXISTS "uq_name" ON "records" ("name")`,
		"ix_age":  `CREATE INDEX IF NOT EXISTS "ix_age" ON "records" ("age")`,
	}, indexes)
}
