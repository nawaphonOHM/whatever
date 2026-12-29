package fieldmap

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

type sizeNested struct {
	Name string
}

type sizeSample struct {
	Nested *sizeNested
	Name   string
	Data   []byte
}

const (
	sizeSampleNameBytes = 3
	sizeSampleDataBytes = 5
	sizeNestedNameBytes = 4
)

func TestEstimateSizeIncludesDynamicValues(t *testing.T) {
	value := sizeSample{Name: "abc", Data: []byte("12345"), Nested: &sizeNested{Name: "test"}}
	want := int64(reflect.TypeFor[sizeSample]().Size() + uintptr(sizeSampleNameBytes+sizeSampleDataBytes) +
		reflect.TypeFor[sizeNested]().Size() + sizeNestedNameBytes)
	require.Equal(t, want, EstimateSize(value))
}

func TestEstimateSizeNilAndNilPointer(t *testing.T) {
	var value *sizeSample
	require.Zero(t, EstimateSize(nil))
	require.Equal(t, int64(reflect.TypeFor[*sizeSample]().Size()), EstimateSize(value))
}
