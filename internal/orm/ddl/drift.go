package ddl

import "fmt"

type driftKind uint8

const (
	driftMissingTable driftKind = iota
	driftMissingColumn
	driftColumnType
	driftNullability
	driftPrimaryKey
	driftMissingIndex
	driftIndexMismatch
	driftExtraColumn
	driftExtraIndex
)

var driftNames = map[driftKind]string{
	driftMissingTable:  "missing table",
	driftMissingColumn: "missing column",
	driftColumnType:    "column type mismatch",
	driftNullability:   "column nullability mismatch",
	driftPrimaryKey:    "primary key mismatch",
	driftMissingIndex:  "missing index",
	driftIndexMismatch: "index definition mismatch",
	driftExtraColumn:   "extra column",
	driftExtraIndex:    "extra index",
}

type drift struct {
	statement  string
	table      string
	column     string
	comparison string
	kind       driftKind
	fixable    bool
	validate   bool
	notNull    bool
}

func (d drift) Error() string {
	return fmt.Sprintf("table %q %s", d.table, d.detail())
}

func (d drift) detail() string {
	detail := driftNames[d.kind]
	if d.column != "" {
		detail += fmt.Sprintf(" column %q", d.column)
	}
	if d.comparison != "" {
		detail += " " + d.comparison
	}
	return detail
}

func driftComparison(expected, actual string) string {
	return fmt.Sprintf("(expected %q, actual %q)", expected, actual)
}
