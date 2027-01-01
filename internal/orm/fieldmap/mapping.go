// This is the text that must appear at the top of source files.

package fieldmap

import (
	"fmt"
	"reflect"
	"slices"
	"sync"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// mappedField associates a validated column with its struct field.
	mappedField struct {
		column string
		field  reflect.StructField
	}

	// Mapping indexes the fields and columns of a struct for reuse.
	Mapping struct {
		typ       reflect.Type
		scanPlans sync.Map
		byColumn  map[string]int
		byName    map[string][]int
		fields    []mappedField
	}
)

// Type returns the struct type described by the mapping.
func (mapping *Mapping) Type() reflect.Type { return mapping.typ }

// Len returns the number of mapped fields.
func (mapping *Mapping) Len() int { return len(mapping.fields) }

// FieldAt returns a defensive copy of the indexed field, or a zero field if invalid.
func (mapping *Mapping) FieldAt(index int) reflect.StructField {
	if !validFieldIndex(mapping, index) {
		return reflect.StructField{}
	}

	return cloneField(mapping.fields[index].field)
}

// ColumnAt returns the indexed column name, or an empty string if invalid.
func (mapping *Mapping) ColumnAt(index int) string {
	if !validFieldIndex(mapping, index) {
		return ""
	}

	return mapping.fields[index].column
}

// ColumnOf returns the column associated with a field in this mapping.
func (mapping *Mapping) ColumnOf(field reflect.StructField) (string, error) {
	index, err := mapping.FieldIndex(field)
	if err != nil {
		return "", err
	}

	return mapping.fields[index].column, nil
}

// FieldIndex finds a field by its name and index path within this mapping.
func (mapping *Mapping) FieldIndex(field reflect.StructField) (int, error) {
	index, ok := mapping.lookupFieldIndex(field)
	if !ok {
		return 0, fmt.Errorf(fieldErrorFormat, contracts.ErrUnknownField, field.Name)
	}

	return index, nil
}

// lookupFieldIndex matches both the field name and its index path.
func (mapping *Mapping) lookupFieldIndex(field reflect.StructField) (int, bool) {
	for _, index := range mapping.byName[field.Name] {
		if slices.Equal(mapping.fields[index].field.Index, field.Index) {
			return index, true
		}
	}

	return 0, false
}

// HasColumn reports whether the mapping contains column; a nil mapping has none.
func (mapping *Mapping) HasColumn(column string) bool {
	if mapping == nil {
		return false
	}

	_, ok := mapping.byColumn[column]

	return ok
}

// fieldsCopy returns fields whose index slices do not alias the cached mapping.
func (mapping *Mapping) fieldsCopy() []reflect.StructField {
	fields := make([]reflect.StructField, 0, mapping.Len())
	for index := range mapping.fields {
		fields = append(fields, cloneField(mapping.fields[index].field))
	}

	return fields
}

// validFieldIndex checks both the mapping and the requested index.
func validFieldIndex(mapping *Mapping, index int) bool {
	if mapping == nil {
		return false
	}

	return index >= 0 && index < len(mapping.fields)
}

// cloneField copies the mutable index path of a reflected field.
func cloneField(field reflect.StructField) reflect.StructField {
	field.Index = append([]int(nil), field.Index...)
	return field
}
