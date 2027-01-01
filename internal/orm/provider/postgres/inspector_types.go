// This is the text that must appear at the top of source files.

package postgres

import (
	"strings"
)

var (
	// normalizedPostgresTypes maps catalog type names to the names used in schema metadata.
	normalizedPostgresTypes = map[string]string{
		"int2": "SMALLINT", "int4": "INTEGER", "int8": "BIGINT", "text": "TEXT",
		"bool": "BOOLEAN", "float4": "REAL", "float8": "DOUBLE PRECISION",
		"timestamptz": "TIMESTAMPTZ", "uuid": "UUID", "bytea": "BYTEA",
		"money": "MONEY", "date": "DATE", "timetz": "TIMETZ",
	}
)

// normalizePostgresType maps known catalog names and uppercases unknown names.
func normalizePostgresType(databaseType string) string {
	if normalized, ok := normalizedPostgresTypes[databaseType]; ok {
		return normalized
	}

	return strings.ToUpper(databaseType)
}
