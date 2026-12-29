package fieldmap

import (
	"fmt"
	"reflect"
	"slices"
	"sync"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type mappedField struct {
	column string
	field  reflect.StructField
}

type Mapping struct {
	typ       reflect.Type
	scanPlans sync.Map
	byColumn  map[string]int
	byName    map[string][]int
	fields    []mappedField
}

func (m *Mapping) Type() reflect.Type { return m.typ }

func (m *Mapping) Len() int { return len(m.fields) }

func (m *Mapping) FieldAt(index int) reflect.StructField {
	if !validFieldIndex(m, index) {
		return reflect.StructField{}
	}
	return cloneField(m.fields[index].field)
}

func (m *Mapping) ColumnAt(index int) string {
	if !validFieldIndex(m, index) {
		return ""
	}
	return m.fields[index].column
}

func (m *Mapping) ColumnOf(field reflect.StructField) (string, error) {
	index, err := m.FieldIndex(field)
	if err != nil {
		return "", err
	}
	return m.fields[index].column, nil
}

func (m *Mapping) FieldIndex(field reflect.StructField) (int, error) {
	index, ok := m.lookupFieldIndex(field)
	if !ok {
		return 0, fmt.Errorf(fieldErrorFormat, contracts.ErrUnknownField, field.Name)
	}
	return index, nil
}

func (m *Mapping) lookupFieldIndex(field reflect.StructField) (int, bool) {
	for _, index := range m.byName[field.Name] {
		if slices.Equal(m.fields[index].field.Index, field.Index) {
			return index, true
		}
	}
	return 0, false
}

func (m *Mapping) HasColumn(column string) bool {
	if m == nil {
		return false
	}
	_, ok := m.byColumn[column]
	return ok
}

func (m *Mapping) fieldsCopy() []reflect.StructField {
	fields := make([]reflect.StructField, 0, m.Len())
	for _, field := range m.fields {
		fields = append(fields, cloneField(field.field))
	}
	return fields
}

func validFieldIndex(mapping *Mapping, index int) bool {
	if mapping == nil {
		return false
	}
	return index >= 0 && index < len(mapping.fields)
}

func cloneField(field reflect.StructField) reflect.StructField {
	field.Index = append([]int(nil), field.Index...)
	return field
}
