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
	generatedIDField      = "ID"
	generatedVersionField = "Version"
	generatedID           = 11
	generatedVersion      = 3
	suppliedID            = 99
)

type generatedRecord struct {
	Created string `db:"created"`
	Value   string `db:"value"`
	ID      int    `db:"id"`
	Version int    `db:"version"`
}

func (*generatedRecord) GetTableNameFor(reflect.Type) string { return "generated_records" }

func TestInsertReturnsEveryOmittedGeneratedAndDefaultValue(t *testing.T) {
	executor := &fakeExecutor{rows: []fakeRow{{
		columns: []string{"created", "id", "version"}, values: []any{"now", generatedID, generatedVersion},
	}}}
	repository := generatedRepository(t, executor)
	record := &generatedRecord{ID: suppliedID, Value: "value"}
	require.NoError(t, repository.Insert(context.Background(), record))
	require.Equal(t, &generatedRecord{
		ID: generatedID, Version: generatedVersion, Created: "now", Value: "value",
	}, record)
	require.Equal(t,
		`INSERT INTO "generated_records" ("value") VALUES ($1) RETURNING "created", "id", "version"`,
		executor.query)
	require.Equal(t, []any{"value"}, executor.queryArgs)
}

func generatedRepository(t *testing.T, executor *fakeExecutor) *Repository[*generatedRecord] {
	t.Helper()
	metadata, err := table.NewBuilder(&generatedRecord{}).PrimaryKey(generatedIDField).
		Identity(generatedIDField, contracts.IdentityAlways).
		Identity(generatedVersionField, contracts.IdentityByDefault).
		Default("Created", "CURRENT_TIMESTAMP").Build()
	require.NoError(t, err)
	repository, err := NewRepository(executor, testDialect{}, metadata)
	require.NoError(t, err)
	return repository
}
