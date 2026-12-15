package fieldmap

import "reflect"

type dynamicSizeHandler func(reflect.Value, func(reflect.Value) int64) int64

var dynamicSizeHandlers = map[reflect.Kind]dynamicSizeHandler{
	reflect.Slice:   sliceSize,
	reflect.Pointer: pointerSize,
	reflect.Struct:  structSize,
	reflect.Array:   arraySize,
}

func EstimateSize(record any) int64 {
	value := reflect.ValueOf(record)
	if !value.IsValid() {
		return 0
	}
	return int64(value.Type().Size()) + dynamicSize(value)
}

func dynamicSize(value reflect.Value) int64 {
	if value.Kind() == reflect.String {
		return int64(value.Len())
	}
	handler := dynamicSizeHandlers[value.Kind()]
	if handler == nil {
		return 0
	}
	return handler(value, dynamicSize)
}

func sliceSize(value reflect.Value, estimate func(reflect.Value) int64) int64 {
	return int64(value.Len())*int64(value.Type().Elem().Size()) + sequenceSize(value, estimate)
}

func pointerSize(value reflect.Value, estimate func(reflect.Value) int64) int64 {
	if value.IsNil() {
		return 0
	}
	return int64(value.Type().Elem().Size()) + estimate(value.Elem())
}

func structSize(value reflect.Value, estimate func(reflect.Value) int64) int64 {
	var size int64
	for field := range value.Fields() {
		size += estimate(value.FieldByIndex(field.Index))
	}
	return size
}

func arraySize(value reflect.Value, estimate func(reflect.Value) int64) int64 {
	return sequenceSize(value, estimate)
}

func sequenceSize(value reflect.Value, estimate func(reflect.Value) int64) int64 {
	var size int64
	for index := 0; index < value.Len(); index++ {
		size += estimate(value.Index(index))
	}
	return size
}
