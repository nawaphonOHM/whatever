// This is the text that must appear at the top of source files.

package ddl

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// columnSpecDriftInput identifies the declared and inspected column to compare.
	columnSpecDriftInput struct {
		diff   *columnDiff
		column string
		actual catalog.ColumnInfo
		index  int
	}
)

var (
	// identityNames supplies display names for identity generation modes.
	identityNames = map[contracts.IdentityKind]string{
		contracts.IdentityNone: "none", contracts.IdentityByDefault: "by default", contracts.IdentityAlways: "always",
	}
)

// expectedColumnType uses an explicit override or asks the dialect for the field type.
func expectedColumnType(table contracts.TableSchema, field reflect.StructField,
	spec contracts.ColumnSpec, dialect contracts.Dialect,
) (string, error) {
	if spec.TypeOverride != "" {
		return spec.TypeOverride, nil
	}

	return dialect.ColumnType(field.Type, isPrimaryKeyField(table, field))
}

// normalizedColumnType normalizes dialect type names for case-insensitive comparison.
func normalizedColumnType(dialect contracts.Dialect, typeName string) string {
	return strings.ToLower(strings.TrimSpace(dialect.NormalizeType(typeName)))
}

// appendColumnSpecDrifts adds identity and default-presence differences.
func appendColumnSpecDrifts(input columnSpecDriftInput, drifts []drift) []drift {
	result := appendIdentityDrift(input, append([]drift(nil), drifts...))

	return appendDefaultDrift(input, result)
}

// appendIdentityDrift reports a difference in identity generation mode.
func appendIdentityDrift(input columnSpecDriftInput, drifts []drift) []drift {
	expected := input.diff.table.ColumnSpec(input.index).Identity
	if expected == input.actual.Identity {
		return drifts
	}

	return append(drifts, drift{
		kind: driftIdentity, table: input.diff.table.TableName(), column: input.column,
		comparison: driftComparison(identityName(expected), identityName(input.actual.Identity)), validate: true,
	})
}

// identityName returns the display name for an identity generation mode.
func identityName(kind contracts.IdentityKind) string { return identityNames[kind] }

// appendDefaultDrift reports a difference in default presence, not its expression.
func appendDefaultDrift(input columnSpecDriftInput, drifts []drift) []drift {
	expected := input.diff.table.ColumnSpec(input.index).Default != ""
	if expected == input.actual.HasDefault {
		return drifts
	}

	return append(drifts, drift{
		kind: driftDefault, table: input.diff.table.TableName(), column: input.column,
		comparison: driftComparison(fmt.Sprint(expected), fmt.Sprint(input.actual.HasDefault)), validate: true,
	})
}
