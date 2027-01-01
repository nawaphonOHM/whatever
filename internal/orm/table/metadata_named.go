// This is the text that must appear at the top of source files.

package table

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (m *Metadata[T]) Query(name contracts.SqlFunctionName) (contracts.Query, bool) {
	functions, ok := m.named[name]
	return functions.query, ok && functions.query != nil
}

func (m *Metadata[T]) Update(name contracts.SqlFunctionName) (contracts.Update, bool) {
	functions, ok := m.named[name]
	return functions.update, ok && functions.update != nil
}

func (m *Metadata[T]) Delete(name contracts.SqlFunctionName) (contracts.Delete, bool) {
	functions, ok := m.named[name]
	return functions.deleteFn, ok && functions.deleteFn != nil
}

func (m *Metadata[T]) Insert(name contracts.SqlFunctionName) (contracts.Insert, bool) {
	functions, ok := m.named[name]
	return functions.insert, ok && functions.insert != nil
}
