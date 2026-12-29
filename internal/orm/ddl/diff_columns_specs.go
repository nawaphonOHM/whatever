package ddl

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/catalog"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type columnSpecDriftInput struct {
	diff   *columnDiff
	column string
	actual catalog.ColumnInfo
	index  int
}

func expectedColumnType(table contracts.TableSchema, field reflect.StructField,
	spec contracts.ColumnSpec, dialect contracts.Dialect,
) (string, error) {
	if spec.TypeOverride != "" {
		return spec.TypeOverride, nil
	}
	return dialect.ColumnType(field.Type, isPrimaryKeyField(table, field))
}

func normalizedColumnType(dialect contracts.Dialect, typeName string) string {
	return strings.ToLower(strings.TrimSpace(dialect.NormalizeType(typeName)))
}

func appendColumnSpecDrifts(input columnSpecDriftInput, drifts []drift) []drift {
	result := appendIdentityDrift(input, append([]drift(nil), drifts...))
	return appendDefaultDrift(input, result)
}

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

var identityNames = map[contracts.IdentityKind]string{
	contracts.IdentityNone: "none", contracts.IdentityByDefault: "by default", contracts.IdentityAlways: "always",
}

func identityName(kind contracts.IdentityKind) string { return identityNames[kind] }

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
