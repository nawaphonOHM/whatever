package crud

import (
	"context"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (r *Repository[T]) scanRows(ctx context.Context, query string, args []any) ([]T, error) {
	var records []T
	err := r.executor.Query(ctx, query, args, func(row contracts.Row) error {
		return r.appendScannedRecord(&records, row)
	})
	return records, err
}

func (r *Repository[T]) appendScannedRecord(records *[]T, row contracts.Row) error {
	record, err := r.scanRecord(row)
	if err != nil {
		return err
	}
	*records = append(*records, record)
	return nil
}

func (r *Repository[T]) scanRecord(row contracts.Row) (T, error) {
	var zero T
	record, err := r.newRecord()
	if err != nil {
		return zero, err
	}
	return r.scanIntoRecord(record, row)
}

func (r *Repository[T]) scanIntoRecord(record T, row contracts.Row) (T, error) {
	var zero T
	instance := reflect.ValueOf(record)
	targets, err := r.mapping.ScanTargets(instance.Elem(), row.Columns())
	if err != nil {
		return zero, err
	}
	if err := row.Scan(targets...); err != nil {
		return zero, err
	}
	return record, nil
}

func (r *Repository[T]) newRecord() (T, error) {
	var zero T
	instance := reflect.New(r.recordType).Interface()
	record, ok := instance.(T)
	if !ok {
		return zero, contracts.ErrNotStructPointer
	}
	return record, nil
}
