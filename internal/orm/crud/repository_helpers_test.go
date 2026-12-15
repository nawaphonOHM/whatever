package crud

import (
	"reflect"
	"testing"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

const (
	testRecordName    = "Ada"
	generatedRecordID = 51
	insertRecordAge   = 37
	foundRecordAge    = 38
	foundRecordID     = 7
	missingRecordID   = 4
	updatedRecordID   = 9
	updatedRecordAge  = 40
)

type testRecord struct {
	Name string `db:"name"`
	ID   int    `db:"id"`
	Age  int    `db:"age"`
}

func (*testRecord) GetTableNameFor(reflect.Type) string { return "records" }

type testDialect struct{}

func (testDialect) Flavor() sqlbuilder.Flavor { return sqlbuilder.PostgreSQL }
func (testDialect) RegexOp(bool) string       { return "~" }

var testColumnTypeResolvers = map[bool]func(reflect.Type) (string, error){
	false: testColumnType, true: testColumnType,
}

func (testDialect) ColumnType(t reflect.Type, isPrimaryKey bool) (string, error) {
	return testColumnTypeResolvers[isPrimaryKey](t)
}

func testColumnType(t reflect.Type) (string, error) {
	if t.Kind() == reflect.Int {
		return "BIGINT", nil
	}
	return "TEXT", nil
}

func testRepository(t *testing.T, executor *fakeExecutor) *Repository[*testRecord] {
	t.Helper()
	metadata, err := table.NewBuilder(&testRecord{}).PrimaryKey("ID").NotNull("Name").Index("ix_age", "Age").Build()
	require.NoError(t, err)
	repository, err := NewRepository(executor, testDialect{}, metadata)
	require.NoError(t, err)
	return repository
}

func testRepositoryWithBatchSize(t *testing.T, executor *fakeExecutor, size int64) *Repository[*testRecord] {
	t.Helper()
	metadata, err := table.NewBuilder(&testRecord{}).PrimaryKey("ID").Build()
	require.NoError(t, err)
	repository, err := NewRepositoryWithReadBatchSize(executor, testDialect{}, metadata, size)
	require.NoError(t, err)
	return repository
}
