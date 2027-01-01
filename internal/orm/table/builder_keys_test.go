// This is the text that must appear at the top of source files.

package table

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

type (
	// optionsRecord supplies configurable table names and fields for option tests.
	optionsRecord struct {
		Name  string `db:"name"`
		Table string `db:"table_name"`
		ID    int    `db:"id"`
		Year  int    `db:"year"`
	}
)

const (
	// optionsTableName is the unqualified table name used by option tests.
	optionsTableName = "options"
)

// GetTableNameFor returns the table name configured on the fixture.
func (r *optionsRecord) GetTableNameFor(reflect.Type) string { return r.Table }

func TestBuildStoresQualifiedCompositeKeyAndColumnOptions(t *testing.T) {
	metadata, err := NewBuilder(&optionsRecord{Table: "main.options"}).
		PrimaryKey("Year", idField).PrimaryKeyName("options_pk").
		Identity(idField, contracts.IdentityAlways).ColumnType("Name", "MONEY").
		Default("Name", "CURRENT_TIMESTAMP").Build()
	require.NoError(t, err)
	require.Equal(t, contracts.QualifiedName{Schema: "main", Table: "options"}, metadata.QualifiedName())
	require.Equal(t, []string{"Year", "ID"}, names(metadata.PrimaryKeys()))
	require.Equal(t, "options_pk", metadata.PrimaryKeyName())
	require.Equal(t, contracts.ColumnSpec{Identity: contracts.IdentityAlways}, metadata.ColumnSpec(2))
	require.Equal(t, contracts.ColumnSpec{TypeOverride: "MONEY", Default: "CURRENT_TIMESTAMP"}, metadata.ColumnSpec(0))
}

func TestBuildRejectsIdentityOnNonIntegerField(t *testing.T) {
	_, err := NewBuilder(&optionsRecord{Table: optionsTableName}).
		PrimaryKey(idField).Identity("Name", contracts.IdentityAlways).Build()
	require.ErrorIs(t, err, contracts.ErrInvalidIdentity)
}

func TestIntegerPrimaryKeyDoesNotImplyIdentity(t *testing.T) {
	metadata, err := NewBuilder(&optionsRecord{Table: optionsTableName}).PrimaryKey(idField).Build()
	require.NoError(t, err)
	require.Equal(t, contracts.IdentityNone, metadata.ColumnSpec(2).Identity)
	require.False(t, metadata.IdentityPrimaryKey())
}

func TestBuildRejectsInvalidQualifiedName(t *testing.T) {
	_, err := NewBuilder(&optionsRecord{Table: "a.b.c"}).PrimaryKey("ID").Build()
	require.ErrorIs(t, err, contracts.ErrInvalidTableName)
}

func TestBuildRejectsSQLInQualifiedNames(t *testing.T) {
	for _, name := range []string{`main.records"; DROP TABLE users; --`, `main"; DROP SCHEMA main; --.records`} {
		t.Run(name, func(t *testing.T) {
			_, err := NewBuilder(&optionsRecord{Table: name}).PrimaryKey(idField).Build()
			require.ErrorIs(t, err, contracts.ErrInvalidTableName)
		})
	}
}
