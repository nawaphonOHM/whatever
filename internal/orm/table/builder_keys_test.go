package table

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

const optionsTableName = "options"

type optionsRecord struct {
	Name  string `db:"name"`
	Table string `db:"table_name"`
	ID    int    `db:"id"`
	Year  int    `db:"year"`
}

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
