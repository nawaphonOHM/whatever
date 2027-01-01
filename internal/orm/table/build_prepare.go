// This is the text that must appear at the top of source files.

package table

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

const (
	// maxQualifiedNameParts allows an optional schema and a table name.
	maxQualifiedNameParts = 2
)

var (
	// tableIdentifierPattern matches the unquoted identifier syntax accepted for table metadata.
	tableIdentifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// prepare validates the instance and derives its table name and field mapping.
func prepare[T contracts.TypedTable](instance T) (buildInput, error) {
	typeOf := reflect.TypeFor[T]()
	err := validateInstance(typeOf, reflect.ValueOf(instance))
	if err != nil {
		return buildInput{}, err
	}

	return prepareFields(instance, typeOf.Elem())
}

// validateInstance requires a non-nil pointer to a struct.
func validateInstance(typeOf reflect.Type, instance reflect.Value) error {
	if !isPointerStructType(typeOf) {
		return contracts.ErrNotStructPointer
	}

	if !isNonNilInstance(instance) {
		return contracts.ErrInvalidInstance
	}

	return nil
}

// isPointerStructType reports whether typeOf is a pointer to a struct.
func isPointerStructType(typeOf reflect.Type) bool {
	return typeOf.Kind() == reflect.Pointer && typeOf.Elem().Kind() == reflect.Struct
}

// isNonNilInstance reports whether the validated pointer value is present and non-nil.
func isNonNilInstance(instance reflect.Value) bool {
	return instance.IsValid() && !instance.IsNil()
}

// prepareFields parses the instance's table name and obtains the struct's field mapping.
func prepareFields[T contracts.TypedTable](instance T, typeOf reflect.Type) (buildInput, error) {
	name := instance.GetTableNameFor(typeOf)

	qualifiedName, err := parseQualifiedName(name)
	if err != nil {
		return buildInput{}, err
	}

	mapping, err := fieldmap.MappingFor(typeOf)
	if err != nil {
		return buildInput{}, err
	}

	return buildInput{tableName: name, qualifiedName: qualifiedName, mapping: mapping}, nil
}

// fieldsFromMapping collects mapped fields in mapping order.
func fieldsFromMapping(mapping *fieldmap.Mapping) []reflect.StructField {
	fields := make([]reflect.StructField, 0, mapping.Len())
	for index := range mapping.Len() {
		fields = append(fields, mapping.FieldAt(index))
	}

	return fields
}

// parseQualifiedName validates an optional schema and required table identifier.
func parseQualifiedName(name string) (contracts.QualifiedName, error) {
	if name == "" {
		return contracts.QualifiedName{}, contracts.ErrMissingTableName
	}

	parts := strings.Split(name, ".")
	if !validTableParts(parts) {
		return contracts.QualifiedName{}, fmt.Errorf("%w: %s", contracts.ErrInvalidTableName, name)
	}

	return qualifiedName(parts), nil
}

// validTableParts accepts at most two valid identifier parts.
func validTableParts(parts []string) bool {
	if len(parts) > maxQualifiedNameParts {
		return false
	}

	return allTablePartsValid(parts)
}

// allTablePartsValid reports whether every part matches the identifier pattern.
func allTablePartsValid(parts []string) bool {
	for _, part := range parts {
		if !tableIdentifierPattern.MatchString(part) {
			return false
		}
	}

	return true
}

// qualifiedName converts validated table name parts into a qualified name.
func qualifiedName(parts []string) contracts.QualifiedName {
	if len(parts) == 1 {
		return contracts.QualifiedName{Table: parts[0]}
	}

	return contracts.QualifiedName{Schema: parts[0], Table: parts[1]}
}
