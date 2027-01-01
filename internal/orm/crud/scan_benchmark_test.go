// This is the text that must appear at the top of source files.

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
		_, err := repository.scanRecord(row)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// benchmarkRepository constructs the repository used by the scan benchmark.
func benchmarkRepository(b *testing.B) *Repository[*testRecord] {
	b.Helper()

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
