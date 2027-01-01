/*
This is the text that must appear at the top of source files.
*/

package sqlbuilder_test

import (
	"reflect"
	"testing"

	hsb "github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/nawaphonOHM/whatever/v3/pkg/sqlbuilder"
)

type (
	// The aliasTestRecord provides a minimal ORM table with a primary key.
	aliasTestRecord struct {
		ID int `db:"id"`
	}

	// The aliasTestDialect supplies the dialect methods needed by the ORM test.
	aliasTestDialect struct{}
)

func TestFlavorConstants(t *testing.T) {
	tests := []struct {
		name string
		got  sqlbuilder.Flavor
		want hsb.Flavor
	}{
		{name: "MySQL", got: sqlbuilder.MySQL, want: hsb.MySQL},
		{name: "PostgreSQL", got: sqlbuilder.PostgreSQL, want: hsb.PostgreSQL},
		{name: "SQLite", got: sqlbuilder.SQLite, want: hsb.SQLite},
		{name: "SQLServer", got: sqlbuilder.SQLServer, want: hsb.SQLServer},
		{name: "CQL", got: sqlbuilder.CQL, want: hsb.CQL},
		{name: "ClickHouse", got: sqlbuilder.ClickHouse, want: hsb.ClickHouse},
		{name: "Presto", got: sqlbuilder.Presto, want: hsb.Presto},
		{name: "Oracle", got: sqlbuilder.Oracle, want: hsb.Oracle},
		{name: "Informix", got: sqlbuilder.Informix, want: hsb.Informix},
		{name: "Doris", got: sqlbuilder.Doris, want: hsb.Doris},
	}

	for i := range tests {
		tt := &tests[i]
		t.Run(tt.name, func(t *testing.T) {
			assertFlavor(t, tt.name, tt.got, tt.want)
		})
	}
}

func TestAliasesInteroperateWithORM(t *testing.T) {
	// Passing these builders to upstream types verifies alias compatibility.
	assertUpstreamBuilderTypes(
		sqlbuilder.PostgreSQL.NewSelectBuilder(),
		sqlbuilder.PostgreSQL.NewInsertBuilder(),
		sqlbuilder.PostgreSQL.NewUpdateBuilder(),
		sqlbuilder.PostgreSQL.NewDeleteBuilder(),
	)

	var _ orm.Query = func(*sqlbuilder.SelectBuilder, ...any) (string, []any) { return "", nil }

	selectBuilder := sqlbuilder.PostgreSQL.NewSelectBuilder()
	selectBuilder.Select("1")

	metadata := buildAliasTestMetadata(t)
	set := orm.Expressions(metadata, aliasTestDialect{}, &selectBuilder.Cond)

	condition := set.Equal1("id", "7")
	query, args := set.OhmWhere(selectBuilder)(condition).Build()

	assertAliasQuery(t, query, args)
}

// assertFlavor checks both the upstream value and its name.
func assertFlavor(t *testing.T, name string, got, want sqlbuilder.Flavor) {
	t.Helper()

	if gotName := got.String(); got != want || gotName != name {
		t.Fatalf("flavor = %v (%q), want %v (%q)", got, gotName, want, name)
	}
}

// assertAliasQuery checks the SQL and arguments produced through the ORM.
func assertAliasQuery(t *testing.T, query string, args []any) {
	t.Helper()

	if query != `SELECT 1 WHERE "id" = $1` {
		t.Errorf("query = %q; want %q", query, `SELECT 1 WHERE "id" = $1`)
	}

	if !reflect.DeepEqual(args, []any{"7"}) {
		t.Errorf("args = %#v; want %#v", args, []any{"7"})
	}
}

// assertUpstreamBuilderTypes accepts upstream types to check alias assignability at compile time.
func assertUpstreamBuilderTypes(
	*hsb.SelectBuilder,
	*hsb.InsertBuilder,
	*hsb.UpdateBuilder,
	*hsb.DeleteBuilder,
) {
}

// buildAliasTestMetadata prepares the table metadata used by the ORM interoperability test.
func buildAliasTestMetadata(t *testing.T) *orm.Metadata[*aliasTestRecord] {
	t.Helper()

	metadata, err := orm.NewTable(&aliasTestRecord{}).PrimaryKey("ID").Build()
	if err != nil {
		t.Fatalf("build table metadata: %v", err)
	}

	return metadata
}

// GetTableNameFor supplies the table name for the test record.
func (*aliasTestRecord) GetTableNameFor(reflect.Type) string { return "items" }

// Flavor selects PostgreSQL placeholders for the test dialect.
func (aliasTestDialect) Flavor() sqlbuilder.Flavor { return sqlbuilder.PostgreSQL }

// ColumnType supplies the test record's SQL column type.
func (aliasTestDialect) ColumnType(reflect.Type, bool) (string, error) {
	return "INTEGER", nil
}

// IdentityClause supplies an empty identity clause for the test dialect.
func (aliasTestDialect) IdentityClause(orm.IdentityKind) string { return "" }

// NormalizeType leaves SQL types unchanged in the test dialect.
func (aliasTestDialect) NormalizeType(sqlType string) string { return sqlType }

// QuoteLiteral wraps a test literal in single quotes.
func (aliasTestDialect) QuoteLiteral(text string) string { return "'" + text + "'" }

// RegexOp supplies the PostgreSQL regex operator for the test dialect.
func (aliasTestDialect) RegexOp(bool) string { return "~" }
