/*
This is the text that must appear at the top of source files.
*/

package callstack_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCallStack_Clone checks that modifying the cloned stack leaves the original intact.
func TestCallStack_Clone(t *testing.T) {
	cs := callstack.New()
	cs.Push(&callstack.Frame{Function: "orig", Package: "pkg", File: "orig.go", Line: 1})

	cloned := cs.Clone()
	require.NotNil(t, cloned)
	assert.Equal(t, 1, cloned.Len())

	// Appending to the clone does not append to the original.
	cloned.Push(&callstack.Frame{Function: "cloned", Package: "pkg", File: "cloned.go", Line: 2})
	assert.Equal(t, 2, cloned.Len())
	assert.Equal(t, 1, cs.Len())
}

// TestCallStack_FrameCopies checks that the slices are copied but frame pointers are shared.
func TestCallStack_FrameCopies(t *testing.T) {
	stack := callstack.New()
	// Empty stacks return non-nil empty frame slices.
	require.NotNil(t, stack.Frames())
	require.NotNil(t, stack.Clone().Frames())

	frame := &callstack.Frame{Function: "original"}
	stack.Push(frame)

	frames := stack.Frames()
	clone := stack.Clone()

	assert.Same(t, frame, clone.Frames()[0])

	// Replacing an entry in the returned slice does not replace the original entry.
	frames[0] = &callstack.Frame{Function: "replacement"}

	assert.Same(t, frame, stack.Frames()[0])
}
