// This is the text that must appear at the top of source files.

package crud

import (
	"reflect"
	"slices"
	"testing"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

type (
	// generatedRecord models generated identity and default-valued columns.
	generatedRecord struct {
		Created string `db:"created"`
		Value   string `db:"value"`
		ID      int    `db:"id"`
		Version int    `db:"version"`
	}

	// defaultRecord supplies a configurable table name for default insert tests.
	defaultRecord struct {
		tableName string
		ID        int `db:"id"`
	}
)

const (
	// generatedIDField identifies the generated primary key field.
	generatedIDField = "ID"
	// generatedVersionField identifies the generated version field.
	generatedVersionField = "Version"
	// generatedID is the identity value returned by the fake executor.
	generatedID = 11
	// generatedVersion is the version value returned by the fake executor.
	generatedVersion = 3
	// suppliedID is the explicit identity value that an always-generated column ignores.
	suppliedID = 99
)

// GetTableNameFor returns the table used for generated-column tests.
func (*generatedRecord) GetTableNameFor(reflect.Type) string { return "generated_records" }

// GetTableNameFor returns the configured default-insert fixture table name.
func (r *defaultRecord) GetTableNameFor(reflect.Type) string { return r.tableName }

func TestDefaultInsertUsesValidatedQualifiedTableAndReturning(t *testing.T) {
	metadata, err := table.NewBuilder(&defaultRecord{tableName: "public.generated"}).PrimaryKey("ID").
		Identity("ID", contracts.IdentityAlways).Build()
	require.NoError(t, err)

	executor := &fakeExecutor{rows: []fakeRow{{columns: []string{"id"}, values: []any{generatedID}}}}
	repository, err := NewRepository(executor, testDialect{}, metadata)
	require.NoError(t, err)

	record := &defaultRecord{}
	require.NoError(t, repository.Insert(t.Context(), record))
	require.Equal(t, generatedID, record.ID)
	require.Equal(t, `INSERT INTO "public"."generated" DEFAULT VALUES RETURNING "id"`, executor.query)
	require.Empty(t, executor.queryArgs)
}

func TestDefaultInsertWithoutReturning(t *testing.T) {
	result := defaultInsert(`"public"."generated"`, nil, sqlbuilder.PostgreSQL)
	require.Equal(t, `INSERT INTO "public"."generated" DEFAULT VALUES`, result.query)
	require.Empty(t, result.args)
	require.False(t, result.returns)
}

func TestCompileInsertKeepsInputAndSQL(t *testing.T) {
	tests := []struct {
		name  string
		input insertSQLInput
		want  insertData
	}{
		{
			name:  "default values",
			input: insertSQLInput{tableName: `"records"`},
			want:  insertData{query: `INSERT INTO "records" DEFAULT VALUES`},
		},
		{
			name:  "default values returning",
			input: insertSQLInput{tableName: `"records"`, returning: []string{"id"}},
			want:  insertData{query: `INSERT INTO "records" DEFAULT VALUES RETURNING "id"`, returns: true},
		},
		{
			name:  "columns",
			input: insertSQLInput{tableName: `"records"`, columns: []string{`"name"`}, args: []any{"Ada"}},
			want:  insertData{query: `INSERT INTO "records" ("name") VALUES ($1)`, args: []any{"Ada"}},
		},
		{
			name: "columns returning",
			input: insertSQLInput{
				tableName: `"records"`, columns: []string{`"name"`}, args: []any{"Ada"}, returning: []string{"id"},
			},
			want: insertData{
				query: `INSERT INTO "records" ("name") VALUES ($1) RETURNING "id"`, args: []any{"Ada"}, returns: true,
			},
		},
	}
	for index := range tests {
		test := &tests[index]
		t.Run(test.name, func(t *testing.T) {
			input := test.input
			before := insertSQLInput{
				tableName: input.tableName, columns: slices.Clone(input.columns),
				args: slices.Clone(input.args), returning: slices.Clone(input.returning),
			}

			result, err := compileInsert(&input, testDialect{})
			require.NoError(t, err)
			require.Equal(t, test.want, result)
			require.Equal(t, before, input)
		})
	}
}

func TestDefaultInsertRejectsSQLInTableName(t *testing.T) {
	_, err := table.NewBuilder(&defaultRecord{tableName: `public.generated; DROP TABLE records`}).
		PrimaryKey("ID").Identity("ID", contracts.IdentityAlways).Build()
	require.ErrorIs(t, err, contracts.ErrInvalidTableName)
}

func TestInsertReturnsEveryOmittedGeneratedAndDefaultValue(t *testing.T) {
	executor := &fakeExecutor{rows: []fakeRow{{
		columns: []string{"created", "id", "version"}, values: []any{"now", generatedID, generatedVersion},
	}}}
	repository := generatedRepository(t, executor)
	record := &generatedRecord{ID: suppliedID, Value: "value"}
	require.NoError(t, repository.Insert(t.Context(), record))
	require.Equal(t, &generatedRecord{
		ID: generatedID, Version: generatedVersion, Created: "now", Value: "value",
	}, record)
	require.Equal(t,
		`INSERT INTO "generated_records" ("value") VALUES ($1) RETURNING "created", "id", "version"`,
		executor.query)
	require.Equal(t, []any{"value"}, executor.queryArgs)
}

// generatedRepository constructs a repository with identity and default-valued fields.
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
