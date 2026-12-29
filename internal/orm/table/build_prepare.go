package table

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

var tableIdentifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func prepare[T contracts.TypedTable](instance T) (buildInput, error) {
	typeOf := reflect.TypeFor[T]()
	if err := validateInstance(typeOf, reflect.ValueOf(instance)); err != nil {
		return buildInput{}, err
	}
	return prepareFields(instance, typeOf.Elem())
}

func validateInstance(typeOf reflect.Type, instance reflect.Value) error {
	if !isPointerStructType(typeOf) {
		return contracts.ErrNotStructPointer
	}
	if !isNonNilInstance(instance) {
		return contracts.ErrInvalidInstance
	}
	return nil
}

func isPointerStructType(typeOf reflect.Type) bool {
	return typeOf.Kind() == reflect.Pointer && typeOf.Elem().Kind() == reflect.Struct
}

func isNonNilInstance(instance reflect.Value) bool {
	return instance.IsValid() && !instance.IsNil()
}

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

func fieldsFromMapping(mapping *fieldmap.Mapping) []reflect.StructField {
	fields := make([]reflect.StructField, 0, mapping.Len())
	for index := 0; index < mapping.Len(); index++ {
		fields = append(fields, mapping.FieldAt(index))
	}
	return fields
}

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

func validTableParts(parts []string) bool {
	if len(parts) > 2 {
		return false
	}
	return allTablePartsValid(parts)
}

func allTablePartsValid(parts []string) bool {
	for _, part := range parts {
		if !tableIdentifierPattern.MatchString(part) {
			return false
		}
	}
	return true
}

func qualifiedName(parts []string) contracts.QualifiedName {
	if len(parts) == 1 {
		return contracts.QualifiedName{Table: parts[0]}
	}
	return contracts.QualifiedName{Schema: parts[0], Table: parts[1]}
}
