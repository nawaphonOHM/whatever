// This is the text that must appear at the top of source files.

package fieldmap

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// structType accepts a struct type or one pointer to a struct type.
func structType(t reflect.Type) (reflect.Type, error) {
	typeOf := dereferenceType(t)
	if typeOf == nil || typeOf.Kind() != reflect.Struct {
		return nil, fmt.Errorf("%w: %v", contracts.ErrInvalidStructType, typeOf)
	}

	return typeOf, nil
}

// dereferenceType removes at most one pointer layer, preserving nil.
func dereferenceType(typeOf reflect.Type) reflect.Type {
	if typeOf == nil {
		return nil
	}

	if typeOf.Kind() == reflect.Pointer {
		return typeOf.Elem()
	}

	return typeOf
}

// structValue resolves an instance to a struct value, rejecting invalid inputs.
func structValue(instance any) (reflect.Value, error) {
	value := reflect.ValueOf(instance)

	value, err := dereferenceValue(value)
	if err != nil {
		return reflect.Value{}, err
	}

	if value.Kind() != reflect.Struct {
		return reflect.Value{}, fmt.Errorf("%w: %T", contracts.ErrInvalidStructType, instance)
	}

	return value, nil
}

// destinationValue requires a non-nil pointer to a struct for scanning.
func destinationValue(instance any) (reflect.Value, error) {
	value := reflect.ValueOf(instance)
	if !isStructPointer(value) {
		return reflect.Value{}, contracts.ErrNotStructPointer
	}

	return value.Elem(), nil
}

// isStructPointer reports whether value is a non-nil pointer to a struct.
func isStructPointer(value reflect.Value) bool {
	return isPointer(value) && !value.IsNil() && value.Elem().Kind() == reflect.Struct
}

// isPointer reports whether value is valid and has pointer kind.
func isPointer(value reflect.Value) bool {
	return value.IsValid() && value.Kind() == reflect.Pointer
}

// dereferenceValue rejects invalid values and dereferences one pointer layer.
func dereferenceValue(value reflect.Value) (reflect.Value, error) {
	if !value.IsValid() {
		return reflect.Value{}, contracts.ErrInvalidInstance
	}

	return dereferencePointer(value)
}

// dereferencePointer leaves non-pointers intact and rejects nil pointers.
func dereferencePointer(value reflect.Value) (reflect.Value, error) {
	if value.Kind() != reflect.Pointer {
		return value, nil
	}

	return dereferenceNonNilPointer(value)
}

// dereferenceNonNilPointer returns the pointee or an invalid-instance error.
func dereferenceNonNilPointer(value reflect.Value) (reflect.Value, error) {
	if value.IsNil() {
		return reflect.Value{}, contracts.ErrInvalidInstance
	}

	return value.Elem(), nil
}
