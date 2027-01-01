/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// testSliceCapacity leaves spare capacity to detect unintended slice sharing.
	testSliceCapacity = 3
)

func TestCloneGroupsKeepsIndependentStorage(t *testing.T) {
	groups := make([]string, 0, testSliceCapacity)

	groups = append(groups, "original")

	for _, next := range []string{"", "child"} {
		cloned := cloneGroups(groups, next)
		require.NotEmpty(t, cloned)

		cloned[0] = "changed"

		assert.Equal(t, "original", groups[0])

		if next != "" {
			assert.Equal(t, next, cloned[1])
		}
	}

	assert.NotNil(t, cloneGroups(nil, ""))
}

func TestMergeTopAttrsKeepsIndependentStorage(t *testing.T) {
	stored := make([]slog.Attr, 0, testSliceCapacity)

	stored = append(stored, slog.String("stored", "value"))

	record := slog.NewRecord(time.Time{}, slog.LevelInfo, "message", 0)
	record.AddAttrs(slog.String("record", "value"))

	merged := mergeTopAttrs(stored, &record, nil)
	require.Len(t, merged, 2)
	assert.Equal(t, "record", merged[1].Key)

	merged[0] = slog.String("changed", "value")

	assert.Equal(t, "stored", stored[0].Key)

	assertEmptyAttrsAreNonNil(t)
}

// assertEmptyAttrsAreNonNil checks the empty attribute conversion results.
func assertEmptyAttrsAreNonNil(t *testing.T) {
	t.Helper()

	empty := slog.NewRecord(time.Time{}, slog.LevelInfo, "message", 0)
	assert.NotNil(t, mergeTopAttrs(nil, &empty, nil))
	assert.NotNil(t, leftoversToAny(nil))
}
