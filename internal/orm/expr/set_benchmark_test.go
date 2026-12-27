package expr

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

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

func benchmarkSet(b *testing.B, metadata *table.Metadata[*expressionRow]) {
	if err := NewSet(metadata, nil, testDialect{}).Err(); err != nil {
		b.Fatal(err)
	}
}
