package table

import (
	"fmt"
	"reflect"
	"regexp"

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
	if err := validateTableName(name); err != nil {
		return buildInput{}, err
	}
	fields, err := fieldmap.Fields(typeOf)
	if err != nil {
		return buildInput{}, err
	}
	return buildInput{tableName: name, fields: fields}, nil
}

func validateTableName(name string) error {
	if name == "" {
		return contracts.ErrMissingTableName
	}
	if !tableIdentifierPattern.MatchString(name) {
		return fmt.Errorf("%w: %s", contracts.ErrInvalidTableName, name)
	}
	return nil
}
