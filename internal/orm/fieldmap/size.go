// This is the text that must appear at the top of source files.

package fieldmap

import (
	"math"
	"reflect"
)

type (
	// dynamicSizeHandler estimates storage referenced by a value of a particular kind.
	dynamicSizeHandler func(reflect.Value, func(reflect.Value) int64) int64
)

var (
	// dynamicSizeHandlers maps compound value kinds to their estimators.
	dynamicSizeHandlers = map[reflect.Kind]dynamicSizeHandler{
		reflect.Slice:   sliceSize,
		reflect.Pointer: pointerSize,
		reflect.Struct:  structSize,
		reflect.Array:   arraySize,
	}
)

// EstimateSize approximates static and recursively referenced storage in bytes,
// saturating at math.MaxInt64. Shared references are counted on each visit;
// cyclic references are not supported.
func EstimateSize(record any) int64 {
	value := reflect.ValueOf(record)
	if !value.IsValid() {
		return 0
	}

	return saturatingAdd(sizeInt64(value.Type().Size()), dynamicSize(value))
}

// sizeInt64 clamps sizes that cannot be represented by the estimator's return type.
func sizeInt64(size uintptr) int64 {
	wide := uint64(size)
	if wide > math.MaxInt64 {
		return math.MaxInt64
	}

	return int64(wide)
}

// saturatingAdd adds nonnegative sizes, clamping the result to math.MaxInt64.
func saturatingAdd(a, b int64) int64 {
	if b > math.MaxInt64-a {
		return math.MaxInt64
	}

	return a + b
}

// saturatingMultiply multiplies nonnegative sizes, clamping to math.MaxInt64.
func saturatingMultiply(a, b int64) int64 {
	if a != 0 && b > math.MaxInt64/a {
		return math.MaxInt64
	}

	return a * b
}

// dynamicSize estimates storage beyond the static size of a value.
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

// sliceSize includes element storage up to the slice's length and recursively referenced values.
func sliceSize(value reflect.Value, estimate func(reflect.Value) int64) int64 {
	static := saturatingMultiply(int64(value.Len()), sizeInt64(value.Type().Elem().Size()))

	return saturatingAdd(static, sequenceSize(value, estimate))
}

// pointerSize includes the pointee's static and recursively referenced storage.
func pointerSize(value reflect.Value, estimate func(reflect.Value) int64) int64 {
	if value.IsNil() {
		return 0
	}

	return saturatingAdd(sizeInt64(value.Type().Elem().Size()), estimate(value.Elem()))
}

// structSize sums the dynamically referenced storage of struct fields.
func structSize(value reflect.Value, estimate func(reflect.Value) int64) int64 {
	var size int64

	for field := range value.Fields() {
		size = saturatingAdd(size, estimate(value.FieldByIndex(field.Index)))
	}

	return size
}

// arraySize sums dynamically referenced storage within the array elements.
func arraySize(value reflect.Value, estimate func(reflect.Value) int64) int64 {
	return sequenceSize(value, estimate)
}

// sequenceSize sums dynamically referenced storage within a slice or array.
func sequenceSize(value reflect.Value, estimate func(reflect.Value) int64) int64 {
	var size int64

	for index := range value.Len() {
		size = saturatingAdd(size, estimate(value.Index(index)))
	}

	return size
}
