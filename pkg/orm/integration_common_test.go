//go:build testcontainers

package orm_test

import (
	"reflect"
	"testing"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
)

const (
	integrationInitialAge         = 36
	integrationUpdatedAge         = 37
	integrationQueryAge           = 36
	integrationExecAge            = 40
	integrationInsertedAge        = 42
	integrationRecordID     int64 = 1
	integrationAffectedRows int64 = 1
)

type integrationRecord struct {
	Name string `db:"name"`
	Age  int    `db:"age"`
	ID   int64  `db:"id"`
}

func (*integrationRecord) GetTableNameFor(reflect.Type) string { return "orm_integration_records" }

func newIntegrationRepository(t *testing.T, client *orm.Client) *orm.Repository[*integrationRecord] {
	t.Helper()
	builder := integrationTableBuilder(client)
	metadata, err := builder.Build()
	if err != nil {
		t.Fatal(err)
	}
	repository, err := orm.NewRepository(client, metadata)
	if err != nil {
		t.Fatal(err)
	}
	return repository
}

func integrationTableBuilder(client *orm.Client) *orm.TableBuilder[*integrationRecord] {
	builder := orm.NewTable(&integrationRecord{}).PrimaryKey("ID").NotNull("Name").Index("ix_orm_age", "Age")
	registerNamedFunctions(builder, client)
	return builder
}

func registerNamedFunctions(builder *orm.TableBuilder[*integrationRecord], client *orm.Client) {
	builder.Query("byAge", queryByAge).
		Query("byName", regexQuery(client)).
		Update("setAge", updateAge).
		Delete("byID", deleteByID).
		Insert("addRecord", insertRecord)
}

func queryByAge(builder *sqlbuilder.SelectBuilder, params ...any) (string, []any) {
	builder.Where(builder.E(`"age"`, params[0]))
	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}
