// This is the text that must appear at the top of source files.

package ddl

import (
	"fmt"
)

type (
	// driftKind identifies which aspect of a schema differs from its declaration.
	driftKind uint8

	// drift records a schema difference and any statement available to repair it.
	drift struct {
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
)

const (
	// driftMissingTable indicates that a declared table was not found.
	driftMissingTable driftKind = iota
	// driftMissingColumn indicates that a declared column was not found.
	driftMissingColumn
	// driftColumnType indicates a difference in column types.
	driftColumnType
	// driftNullability indicates a difference in column nullability.
	driftNullability
	// driftPrimaryKey indicates a difference in primary key columns.
	driftPrimaryKey
	// driftMissingIndex indicates that a declared index was not found.
	driftMissingIndex
	// driftIndexMismatch indicates a difference in index definitions.
	driftIndexMismatch
	// driftIdentity indicates a difference in identity generation.
	driftIdentity
	// driftDefault indicates a difference in column defaults.
	driftDefault
	// driftMissingCheck indicates that a declared check constraint was not found.
	driftMissingCheck
	// driftComment indicates a difference in schema comments.
	driftComment
	// driftSchema indicates a difference in table schemas.
	driftSchema
	// driftExtraColumn indicates a database column absent from the declaration.
	driftExtraColumn
	// driftExtraIndex indicates a database index absent from the declaration.
	driftExtraIndex
)

var (
	// driftNames provides human-readable descriptions for schema differences.
	driftNames = map[driftKind]string{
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
)

// Error formats the affected table and its schema difference.
func (d drift) Error() string {
	return fmt.Sprintf("table %q %s", d.table, d.detail())
}

// detail combines the kind description with any available context.
func (d drift) detail() string {
	detail := driftNames[d.kind]
	return detail + d.columnDetail() + d.constraintDetail() + d.comparisonDetail()
}

// columnDetail identifies the affected column when one is recorded.
func (d drift) columnDetail() string {
	if d.column == "" {
		return ""
	}

	return fmt.Sprintf(" column %q", d.column)
}

// constraintDetail identifies the affected constraint when one is recorded.
func (d drift) constraintDetail() string {
	if d.constraint == "" {
		return ""
	}

	return fmt.Sprintf(" constraint %q", d.constraint)
}

// comparisonDetail includes the recorded expected and actual values when present.
func (d drift) comparisonDetail() string {
	if d.comparison == "" {
		return ""
	}

	return " " + d.comparison
}

// driftComparison formats expected and actual values for a drift description.
func driftComparison(expected, actual string) string {
	return fmt.Sprintf("(expected %q, actual %q)", expected, actual)
}
