package fieldmap

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func structType(t reflect.Type) (reflect.Type, error) {
	typeOf := dereferenceType(t)
	if typeOf == nil || typeOf.Kind() != reflect.Struct {
		return nil, fmt.Errorf("%w: %v", contracts.ErrInvalidStructType, typeOf)
	}
	return typeOf, nil
}

func dereferenceType(typeOf reflect.Type) reflect.Type {
	if typeOf == nil {
		return nil
	}
	if typeOf.Kind() == reflect.Pointer {
		return typeOf.Elem()
	}
	return typeOf
}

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

func destinationValue(instance any) (reflect.Value, error) {
	value := reflect.ValueOf(instance)
	if !isStructPointer(value) {
		return reflect.Value{}, contracts.ErrNotStructPointer
	}
	return value.Elem(), nil
}

func isStructPointer(value reflect.Value) bool {
	return isPointer(value) && !value.IsNil() && value.Elem().Kind() == reflect.Struct
}

func isPointer(value reflect.Value) bool {
	return value.IsValid() && value.Kind() == reflect.Pointer
}

func dereferenceValue(value reflect.Value) (reflect.Value, error) {
	if !value.IsValid() {
		return reflect.Value{}, contracts.ErrInvalidInstance
	}
	return dereferencePointer(value)
}

func dereferencePointer(value reflect.Value) (reflect.Value, error) {
	if value.Kind() != reflect.Pointer {
		return value, nil
	}
	return dereferenceNonNilPointer(value)
}

func dereferenceNonNilPointer(value reflect.Value) (reflect.Value, error) {
	if value.IsNil() {
		return reflect.Value{}, contracts.ErrInvalidInstance
	}
	return value.Elem(), nil
}
