// This is the text that must appear at the top of source files.

package expr

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

// BenchmarkExpressionsSet measures expression set initialization with cached metadata.
func BenchmarkExpressionsSet(b *testing.B) {
	metadata, err := table.NewBuilder(&expressionRow{}).PrimaryKey("Age").Build()
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		benchmarkSet(b, metadata)
	}
}

// benchmarkSet initializes a set and fails the benchmark if initialization fails.
func benchmarkSet(b *testing.B, metadata *table.Metadata[*expressionRow]) {
	b.Helper()

	err := NewSet(metadata, nil, testDialect{}).Err()
	if err != nil {
		b.Fatal(err)
	}
}
