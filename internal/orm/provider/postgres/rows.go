package postgres

import "github.com/jackc/pgx/v5"

type row struct{ rows pgx.Rows }

func newRow(rows pgx.Rows) row { return row{rows: rows} }

func (r row) Columns() []string {
	descriptions := r.rows.FieldDescriptions()
	columns := make([]string, 0, len(descriptions))
	for _, description := range descriptions {
		columns = append(columns, description.Name)
	}
	return columns
}

func (r row) Scan(dest ...any) error { return r.rows.Scan(dest...) }
