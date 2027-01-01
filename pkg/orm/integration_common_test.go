//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"reflect"
	"testing"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
)

type (
	// integrationRecord is the model used by the basic integration tests.
	integrationRecord struct {
		Name string `db:"name"`
		Age  int    `db:"age"`
		ID   int64  `db:"id"`
	}
)

const (
	// integrationInitialAge is the age of the initial test record.
	integrationInitialAge = 36
	// integrationUpdatedAge is the age assigned by the CRUD update.
	integrationUpdatedAge = 37
	// integrationQueryAge selects the initial record in named queries.
	integrationQueryAge = 36
	// integrationExecAge is the age assigned by the named update.
	integrationExecAge = 40
	// integrationInsertedAge is used for additional test records.
	integrationInsertedAge = 42
	// integrationRecordID identifies the initial record in named commands.
	integrationRecordID int64 = 1
	// integrationAffectedRows is the expected count for single-record commands.
	integrationAffectedRows int64 = 1
	// integrationRestoredDDLCount counts the column and index restored by update.
	integrationRestoredDDLCount = 2
	// integrationBatchRecordCount is the number of records in batch tests.
	integrationBatchRecordCount = 3
	// integrationRecordTable names the table backing integrationRecord.
	integrationRecordTable = "orm_integration_records"
)

// GetTableNameFor returns the integration record's table name.
func (*integrationRecord) GetTableNameFor(reflect.Type) string { return integrationRecordTable }

// newIntegrationRepository builds a repository for integration records.
func newIntegrationRepository(t *testing.T, client *orm.Client) *orm.Repository[*integrationRecord] {
	t.Helper()

	metadata := newIntegrationMetadata(t, client)

	repository, err := orm.NewRepository(client, metadata)
	if err != nil {
		t.Fatal(err)
	}

	return repository
}

// newIntegrationMetadata builds the integration table metadata.
func newIntegrationMetadata(t *testing.T, client *orm.Client) *orm.Metadata[*integrationRecord] {
	t.Helper()

	metadata, err := integrationTableBuilder(client).Build()
	if err != nil {
		t.Fatal(err)
	}

	return metadata
}

// integrationTableBuilder configures columns, an index, and named functions.
func integrationTableBuilder(client *orm.Client) *orm.TableBuilder[*integrationRecord] {
	builder := orm.NewTable(&integrationRecord{}).PrimaryKey("ID").Identity("ID", orm.IdentityByDefault).
		NotNull("Name").Index("ix_orm_age", "Age")
	registerNamedFunctions(builder, client)

	return builder
}

// registerNamedFunctions installs the query and mutation callbacks used by tests.
func registerNamedFunctions(builder *orm.TableBuilder[*integrationRecord], client *orm.Client) {
	builder.Query("byAge", queryByAge).
		Query("byName", regexQuery(client)).
		Update("setAge", updateAge).
		Delete("byID", deleteByID).
		Insert("addRecord", insertRecord)
}

// queryByAge builds a query selecting records with the supplied age.
func queryByAge(builder *sqlbuilder.SelectBuilder, params ...any) (string, []any) {
	builder.Where(builder.E(`"age"`, params[0]))

	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}
