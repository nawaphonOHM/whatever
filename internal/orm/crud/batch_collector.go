package crud

import "github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"

type batchCollector[T any] struct {
	handler func([]T) error
	records []T
	limit   int64
	size    int64
}

func newBatchCollector[T any](limit int64, handler func([]T) error) *batchCollector[T] {
	return &batchCollector[T]{limit: limit, handler: handler}
}

func (c *batchCollector[T]) Add(record T) error {
	c.records = append(c.records, record)
	c.size += fieldmap.EstimateSize(record)
	if c.size < c.limit {
		return nil
	}
	return c.Flush()
}

func (c *batchCollector[T]) Flush() error {
	if len(c.records) == 0 {
		return nil
	}
	records := c.records
	c.records = nil
	c.size = 0
	return c.handler(records)
}
