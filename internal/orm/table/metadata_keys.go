// This is the text that must appear at the top of source files.

package table

import (
	"reflect"
	"slices"
)

func (m *Metadata[T]) PrimaryKey() reflect.StructField { return m.PrimaryKeys()[0] }

func (m *Metadata[T]) PrimaryKeys() []reflect.StructField {
	return cloneStructFields(m.derived.primaryKeys)
}

func (m *Metadata[T]) PrimaryKeyName() string { return m.derived.primaryKeyName }

func (m *Metadata[T]) PrimaryKeyIndexes() []int {
	return append([]int(nil), m.derived.primaryKeyIndex...)
}

func (m *Metadata[T]) PrimaryKeyIndex() int { return m.derived.primaryKeyIndex[0] }

func (m *Metadata[T]) IsPrimaryKeyIndex(index int) bool {
	return slices.Contains(m.derived.primaryKeyIndex, index)
}

func (m *Metadata[T]) PrimaryKeyColumn() string {
	return m.mapping.ColumnAt(m.derived.primaryKeyIndex[0])
}

func (m *Metadata[T]) IdentityPrimaryKey() bool {
	return m.ColumnSpec(m.PrimaryKeyIndex()).Identity != 0
}

// fieldIndexes resolves each field's index in the mapping, preserving field order.
func fieldIndexes(mapping interface {
	FieldIndex(reflect.StructField) (int, error)
}, fields []reflect.StructField) ([]int, error) {
	indexes := make([]int, 0, len(fields))
	for fieldIndex := range fields {
		index, err := mapping.FieldIndex(fields[fieldIndex])
		if err != nil {
			return nil, err
		}

		indexes = append(indexes, index)
	}

	return indexes, nil
}
