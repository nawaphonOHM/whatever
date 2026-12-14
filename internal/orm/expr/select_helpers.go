package expr

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

func (s *Set) quoteTables(names []contracts.TableName) ([]string, error) {
	tables := make([]string, 0, len(names))
	for _, name := range names {
		table, err := s.quoteName(string(name))
		if err != nil {
			return nil, err
		}
		tables = append(tables, table)
	}
	return tables, nil
}
