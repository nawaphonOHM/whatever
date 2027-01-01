// This is the text that must appear at the top of source files.

package postgres

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizePostgresTypes(t *testing.T) {
	tests := map[string]string{
		"int2": "SMALLINT", "int4": "INTEGER", "int8": "BIGINT", "text": "TEXT",
		"bool": "BOOLEAN", "float4": "REAL", "float8": "DOUBLE PRECISION",
		"timestamptz": "TIMESTAMPTZ", "uuid": "UUID", "bytea": "BYTEA", "custom": "CUSTOM",
		"money": "MONEY", "date": "DATE", "timetz": "TIMETZ",
	}
	for databaseType, expected := range tests {
		require.Equal(t, expected, normalizePostgresType(databaseType))
	}
}
