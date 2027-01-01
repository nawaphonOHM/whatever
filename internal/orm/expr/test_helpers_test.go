// This is the text that must appear at the top of source files.

package expr

import (
	"testing"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
	"github.com/stretchr/testify/require"
)

// newTestSet constructs an expression set for the mapped test record.
func newTestSet(t *testing.T, cond *sqlbuilder.Cond) *Set {
	t.Helper()

	metadata, err := table.NewBuilder(&expressionRow{}).PrimaryKey("Age").Build()
	require.NoError(t, err)

	return NewSet(metadata, cond, testDialect{})
}
