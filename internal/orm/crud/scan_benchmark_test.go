package crud

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

func BenchmarkScanRecord(b *testing.B) {
	repository := benchmarkRepository(b)
	row := fakeRow{
		columns: []string{"name", "id", "age"},
		values:  []any{testRecordName, foundRecordID, foundRecordAge},
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := repository.scanRecord(row); err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkRepository(b *testing.B) *Repository[*testRecord] {
	metadata, err := table.NewBuilder(&testRecord{}).PrimaryKey("ID").Build()
	if err != nil {
		b.Fatal(err)
	}
	repository, err := NewRepository(&fakeExecutor{}, testDialect{}, metadata)
	if err != nil {
		b.Fatal(err)
	}
	return repository
}
