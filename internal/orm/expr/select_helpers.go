// This is the text that must appear at the top of source files.

package expr

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// quoteTables validates and quotes each requested table in order.
func (set *Set) quoteTables(names []contracts.TableName) ([]string, error) {
	tables := make([]string, 0, len(names))
	for _, name := range names {
		table, err := set.quoteTable(name)
		if err != nil {
			return nil, err
		}

		tables = append(tables, table)
	}

	return tables, nil
}
