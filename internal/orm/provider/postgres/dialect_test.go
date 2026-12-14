package postgres

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

func TestDialectMapsPostgresTypesAndRegex(t *testing.T) {
	dialect := Dialect{}
	require.Equal(t, sqlbuilder.PostgreSQL, dialect.Flavor())
	require.Equal(t, "~", dialect.RegexOp(false))
	require.Equal(t, "!~", dialect.RegexOp(true))
	tests := []struct {
		typeOf reflect.Type
		want   string
	}{
		{reflect.TypeFor[int64](), "BIGINT"},
		{reflect.TypeFor[string](), "TEXT"},
		{reflect.TypeFor[time.Time](), "TIMESTAMPTZ"},
		{reflect.TypeFor[uuid.UUID](), "UUID"},
		{reflect.TypeFor[[]byte](), "BYTEA"},
	}
	for _, test := range tests {
		got, err := dialect.ColumnType(test.typeOf, false)
		require.NoError(t, err)
		require.Equal(t, test.want, got)
	}
}

func TestDialectRejectsUnsupportedType(t *testing.T) {
	_, err := (Dialect{}).ColumnType(reflect.TypeFor[complex64](), false)
	require.ErrorIs(t, err, contracts.ErrUnsupportedType)
}
