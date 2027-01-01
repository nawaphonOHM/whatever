// This is the text that must appear at the top of source files.

package crud

import (
	"math"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

type (
	// batchCollector accumulates records until their estimated size reaches the limit.
	batchCollector[T any] struct {
		handler func([]T) error
		records []T
		limit   int64
		size    int64
	}
)

// newBatchCollector creates a collector that sends batches to handler.
func newBatchCollector[T any](limit int64, handler func([]T) error) *batchCollector[T] {
	return &batchCollector[T]{limit: limit, handler: handler}
}

// Add appends a record and flushes once the estimated size reaches the limit.
func (collector *batchCollector[T]) Add(record T) error {
	collector.records = append(collector.records, record)

	size := fieldmap.EstimateSize(record)
	if size > 0 && collector.size > math.MaxInt64-size {
		collector.size = math.MaxInt64
	} else {
		collector.size += size
	}

	if collector.size < collector.limit {
		return nil
	}

	return collector.Flush()
}

// Flush sends any accumulated records to the handler and resets the batch.
func (collector *batchCollector[T]) Flush() error {
	if len(collector.records) == 0 {
		return nil
	}

	records := collector.records

	collector.records = nil
	collector.size = 0

	return collector.handler(records)
}
