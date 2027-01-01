// This is the text that must appear at the top of source files.

package crud

import (
	"errors"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBatchCollectorSizeBoundaries(t *testing.T) {
	record := [2]byte{1, 2}
	tests := []struct {
		name      string
		limit     int64
		initial   int64
		wantSize  int64
		wantFlush bool
	}{
		{name: "below limit", limit: 5, initial: 2, wantSize: 4},
		{name: "ordinary limit reached", limit: 4, initial: 2, wantFlush: true},
		{name: "maximum limit reached exactly", limit: math.MaxInt64, initial: math.MaxInt64 - 2, wantFlush: true},
		{name: "maximum limit crossed", limit: math.MaxInt64, initial: math.MaxInt64 - 1, wantFlush: true},
	}

	for index := range tests {
		test := &tests[index]
		t.Run(test.name, func(t *testing.T) {
			var batches [][][2]byte

			collector := newBatchCollector(test.limit, func(batch [][2]byte) error {
				batches = append(batches, batch)
				return nil
			})
			// Simulate prior accumulation without allocating an enormous batch.
			collector.records = append(collector.records, record)
			collector.size = test.initial

			require.NoError(t, collector.Add(record))

			if test.wantFlush {
				require.Equal(t, [][][2]byte{{record, record}}, batches)
				require.Empty(t, collector.records)
				require.Zero(t, collector.size)
			} else {
				require.Empty(t, batches)
				require.Equal(t, [][2]byte{record, record}, collector.records)
				require.Equal(t, test.wantSize, collector.size)
			}
		})
	}
}

func TestBatchCollectorOverflowPropagatesHandlerError(t *testing.T) {
	want := errors.New("handler failed")

	var calls int

	collector := newBatchCollector(math.MaxInt64, func(batch [][2]byte) error {
		calls++

		require.Equal(t, [][2]byte{{1, 2}, {3, 4}}, batch)

		return want
	})

	collector.records = [][2]byte{{1, 2}}
	collector.size = math.MaxInt64 - 1

	require.ErrorIs(t, collector.Add([2]byte{3, 4}), want)
	require.Equal(t, 1, calls)
	require.Empty(t, collector.records)
	require.Zero(t, collector.size)
	require.NoError(t, collector.Flush())
	require.Equal(t, 1, calls)
}
