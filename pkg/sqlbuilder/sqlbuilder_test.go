package sqlbuilder_test

import (
	"reflect"
	"testing"

	hsb "github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/nawaphonOHM/whatever/v3/pkg/sqlbuilder"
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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFlavor(t, tt.name, tt.got, tt.want)
		})
	}
}

func assertFlavor(t *testing.T, name string, got, want sqlbuilder.Flavor) {
	t.Helper()
	if gotName := got.String(); got != want || gotName != name {
		t.Fatalf("flavor = %v (%q), want %v (%q)", got, gotName, want, name)
	}
}

func TestAliasesInteroperateWithORM(t *testing.T) {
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
	if query != `SELECT 1 WHERE "id" = $1` || !reflect.DeepEqual(args, []any{"7"}) {
		t.Fatalf("query and args = %q, %#v; want %q, %#v", query, args, `SELECT 1 WHERE "id" = $1`, []any{"7"})
	}
}

func assertUpstreamBuilderTypes(
	*hsb.SelectBuilder,
	*hsb.InsertBuilder,
	*hsb.UpdateBuilder,
	*hsb.DeleteBuilder,
) {
}

func buildAliasTestMetadata(t *testing.T) *orm.Metadata[*aliasTestRecord] {
	t.Helper()
	metadata, err := orm.NewTable(&aliasTestRecord{}).PrimaryKey("ID").Build()
	if err != nil {
		t.Fatalf("build table metadata: %v", err)
	}
	return metadata
}

type aliasTestRecord struct {
	ID int `db:"id"`
}

func (*aliasTestRecord) GetTableNameFor(reflect.Type) string { return "items" }

type aliasTestDialect struct{}

func (aliasTestDialect) Flavor() sqlbuilder.Flavor { return sqlbuilder.PostgreSQL }
func (aliasTestDialect) ColumnType(reflect.Type, bool) (string, error) {
	return "INTEGER", nil
}
func (aliasTestDialect) IdentityClause(orm.IdentityKind) string { return "" }
func (aliasTestDialect) NormalizeType(sqlType string) string    { return sqlType }
func (aliasTestDialect) QuoteLiteral(text string) string        { return "'" + text + "'" }
func (aliasTestDialect) RegexOp(bool) string                    { return "~" }
