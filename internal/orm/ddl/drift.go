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
	driftIdentity
	driftDefault
	driftMissingCheck
	driftComment
	driftSchema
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
	driftIdentity:      "identity generation mismatch",
	driftDefault:       "column default mismatch",
	driftMissingCheck:  "missing check constraint",
	driftComment:       "comment mismatch",
	driftSchema:        "schema mismatch",
}

type drift struct {
	statement  string
	table      string
	column     string
	constraint string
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
	return detail + d.columnDetail() + d.constraintDetail() + d.comparisonDetail()
}

func (d drift) columnDetail() string {
	if d.column == "" {
		return ""
	}
	return fmt.Sprintf(" column %q", d.column)
}

func (d drift) constraintDetail() string {
	if d.constraint == "" {
		return ""
	}
	return fmt.Sprintf(" constraint %q", d.constraint)
}

func (d drift) comparisonDetail() string {
	if d.comparison == "" {
		return ""
	}
	return " " + d.comparison
}

func driftComparison(expected, actual string) string {
	return fmt.Sprintf("(expected %q, actual %q)", expected, actual)
}
