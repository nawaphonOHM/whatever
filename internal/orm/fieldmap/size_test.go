// This is the text that must appear at the top of source files.

package fieldmap

import (
	"math"
	"reflect"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

type (
	// sizeNested provides dynamically allocated content for sizeSample.
	sizeNested struct {
		Name string
	}

	// sizeSample exercises pointer, string, and slice size estimation.
	sizeSample struct {
		Nested *sizeNested
		Name   string
		Data   []byte
	}
)

const (
	// sizeSampleNameBytes is the length of the sample's name.
	sizeSampleNameBytes = 3
	// sizeSampleDataBytes is the length of the sample's data.
	sizeSampleDataBytes = 5
	// sizeNestedNameBytes is the length of the nested name.
	sizeNestedNameBytes = 4
)

// TestEstimateSizeIncludesDynamicValues checks static and referenced storage in a nested record.
func TestEstimateSizeIncludesDynamicValues(t *testing.T) {
	value := sizeSample{Name: "abc", Data: []byte("12345"), Nested: &sizeNested{Name: "test"}}
	want := reflect.TypeFor[sizeSample]().Size() + uintptr(sizeSampleNameBytes+sizeSampleDataBytes) +
		reflect.TypeFor[sizeNested]().Size() + sizeNestedNameBytes

	require.EqualValues(t, want, EstimateSize(value))
}

// TestEstimateSizeNilAndNilPointer checks estimates for a nil interface and a nil pointer.
func TestEstimateSizeNilAndNilPointer(t *testing.T) {
	var value *sizeSample

	require.Zero(t, EstimateSize(nil))
	require.EqualValues(t, reflect.TypeFor[*sizeSample]().Size(), EstimateSize(value))
}

// TestSizeInt64Bounds checks conversion and clamping at the architecture's size limits.
func TestSizeInt64Bounds(t *testing.T) {
	require.Zero(t, sizeInt64(0))
	require.Equal(t, int64(1024), sizeInt64(1024))

	maximum := ^uintptr(0)
	if strconv.IntSize == 64 {
		require.Equal(t, int64(math.MaxInt64-1), sizeInt64(maximum>>1-1))
		require.Equal(t, int64(math.MaxInt64), sizeInt64(maximum>>1))
		require.Equal(t, int64(math.MaxInt64), sizeInt64(maximum>>1+1))
		require.Equal(t, int64(math.MaxInt64), sizeInt64(maximum))
	} else {
		require.Equal(t, int64(math.MaxUint32), sizeInt64(maximum))
	}
}

// TestEstimateSizeEmptySliceOfOversizedElement checks that no element storage is counted for an empty slice.
func TestEstimateSizeEmptySliceOfOversizedElement(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Skip("uintptr cannot exceed int64 on this architecture")
	}

	element := reflect.ArrayOf(math.MaxInt/2+1, reflect.TypeFor[uint16]())
	value := reflect.Zero(reflect.SliceOf(element)).Interface()

	require.EqualValues(t, reflect.TypeOf(value).Size(), EstimateSize(value))
}

// TestSizeHandlersSaturate checks that recursive estimates cannot overflow the size handlers.
func TestSizeHandlersSaturate(t *testing.T) {
	maximum := func(reflect.Value) int64 { return math.MaxInt64 }
	halfMaximum := func(reflect.Value) int64 { return math.MaxInt64/2 + 1 }
	value := 1

	t.Run("slice storage plus elements", func(t *testing.T) {
		require.Equal(t, int64(math.MaxInt64), sliceSize(reflect.ValueOf([]byte{1}), maximum))
	})
	t.Run("pointer storage plus pointee", func(t *testing.T) {
		require.Equal(t, int64(math.MaxInt64), pointerSize(reflect.ValueOf(&value), maximum))
	})
	t.Run("struct fields", func(t *testing.T) {
		require.Equal(t, int64(math.MaxInt64), structSize(reflect.ValueOf(struct{ A, B int }{}), halfMaximum))
	})
	t.Run("sequence elements", func(t *testing.T) {
		require.Equal(t, int64(math.MaxInt64), sequenceSize(reflect.ValueOf([2]int{}), halfMaximum))
	})
}

// TestEstimateSizeCountsSharedReferences checks that each occurrence of a shared pointer is counted.
func TestEstimateSizeCountsSharedReferences(t *testing.T) {
	shared := &sizeNested{Name: "test"}
	value := []*sizeNested{shared, shared}
	want := reflect.TypeOf(value).Size() + uintptr(len(value))*reflect.TypeFor[*sizeNested]().Size() +
		uintptr(len(value))*(reflect.TypeFor[sizeNested]().Size()+uintptr(len(shared.Name)))

	require.EqualValues(t, want, EstimateSize(value))
}

// TestSaturatingSizeArithmetic checks addition and multiplication at their overflow boundaries.
func TestSaturatingSizeArithmetic(t *testing.T) {
	t.Run("addition", func(t *testing.T) {
		tests := []struct {
			a, b int64
			want int64
		}{
			{0, 0, 0},
			{10, 20, 30},
			{math.MaxInt64, 0, math.MaxInt64},
			{math.MaxInt64 - 1, 1, math.MaxInt64},
			{math.MaxInt64 - 1, 2, math.MaxInt64},
			{math.MaxInt64, math.MaxInt64, math.MaxInt64},
		}
		for _, test := range tests {
			require.Equal(t, test.want, saturatingAdd(test.a, test.b))
		}
	})

	t.Run("multiplication", func(t *testing.T) {
		tests := []struct {
			a, b int64
			want int64
		}{
			{0, math.MaxInt64, 0},
			{math.MaxInt64, 0, 0},
			{3, 5, 15},
			{math.MaxInt64, 1, math.MaxInt64},
			{math.MaxInt64 / 2, 2, math.MaxInt64 - 1},
			{math.MaxInt64/2 + 1, 2, math.MaxInt64},
			{math.MaxInt64, math.MaxInt64, math.MaxInt64},
		}
		for _, test := range tests {
			require.Equal(t, test.want, saturatingMultiply(test.a, test.b))
		}
	})
}
