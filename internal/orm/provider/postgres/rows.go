// This is the text that must appear at the top of source files.

package postgres

import (
	"github.com/jackc/pgx/v5"
)

type (
	// row adapts the current pgx result row to the provider's row contract.
	row struct{ rows pgx.Rows }
)

// newRow wraps a pgx result positioned at the current row.
func newRow(rows pgx.Rows) row { return row{rows: rows} }

// Columns returns the names of the columns in the current result set.
func (r row) Columns() []string {
	descriptions := r.rows.FieldDescriptions()
	columns := make([]string, 0, len(descriptions))
	for index := range descriptions {
		columns = append(columns, descriptions[index].Name)
	}

	return columns
}

// Scan copies the current row's values into dest.
func (r row) Scan(dest ...any) error { return r.rows.Scan(dest...) }
