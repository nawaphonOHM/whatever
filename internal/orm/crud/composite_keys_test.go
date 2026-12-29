package crud

import (
	"context"
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

const (
	compositeYear  = 2025
	compositeMonth = 6
)

type compositeRecord struct {
	Value string `db:"value"`
	Year  int    `db:"year"`
	Month int    `db:"month"`
}

func (*compositeRecord) GetTableNameFor(reflect.Type) string { return "main.composite_records" }

func compositeRepository(t *testing.T, executor *fakeExecutor) *Repository[*compositeRecord] {
	t.Helper()
	metadata, err := table.NewBuilder(&compositeRecord{}).PrimaryKey("Year", "Month").Build()
	require.NoError(t, err)
	repository, err := NewRepository(executor, testDialect{}, metadata)
	require.NoError(t, err)
	return repository
}

func TestFindByKeyUsesCompositeQualifiedKey(t *testing.T) {
	executor := &fakeExecutor{rows: []fakeRow{{
		columns: []string{"year", "month", "value"}, values: []any{compositeYear, compositeMonth, "interest"},
	}}}
	record, err := compositeRepository(t, executor).FindByKey(context.Background(),
		&compositeRecord{Year: compositeYear, Month: compositeMonth})
	require.NoError(t, err)
	require.Equal(t, &compositeRecord{Year: compositeYear, Month: compositeMonth, Value: "interest"}, record)
	require.Equal(t,
		`SELECT "value", "year", "month" FROM "main"."composite_records" WHERE "year" = $1 AND "month" = $2`,
		executor.query)
	require.Equal(t, []any{compositeYear, compositeMonth}, executor.queryArgs)
}

func TestUpdateAndDeleteUseEveryCompositeKey(t *testing.T) {
	executor := &fakeExecutor{affected: 1}
	repository := compositeRepository(t, executor)
	require.NoError(t, repository.Update(context.Background(),
		&compositeRecord{Year: compositeYear, Month: compositeMonth, Value: "updated"}))
	_, err := repository.DeleteByKey(context.Background(),
		&compositeRecord{Year: compositeYear, Month: compositeMonth})
	require.NoError(t, err)
	require.Equal(t, `UPDATE "main"."composite_records" SET "value" = $1 WHERE "year" = $2 AND "month" = $3`,
		executor.execs[0])
	require.Equal(t, []any{"updated", compositeYear, compositeMonth}, executor.execArgs[0])
	require.Equal(t, `DELETE FROM "main"."composite_records" WHERE "year" = $1 AND "month" = $2`,
		executor.execs[1])
	require.Equal(t, []any{compositeYear, compositeMonth}, executor.execArgs[1])
}

func TestCompositeKeyOperationsRejectZeroKeyParts(t *testing.T) {
	repository := compositeRepository(t, &fakeExecutor{})
	_, err := repository.FindByKey(context.Background(), &compositeRecord{Year: compositeYear})
	require.ErrorIs(t, err, contracts.ErrEmptyPrimaryKey)
	_, err = repository.DeleteByKey(context.Background(), &compositeRecord{Month: compositeMonth})
	require.ErrorIs(t, err, contracts.ErrEmptyPrimaryKey)
}
