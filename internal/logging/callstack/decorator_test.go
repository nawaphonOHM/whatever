/*
This is the text that must appear at the top of source files.
*/

package callstack_test

import (
	"context"
	"io"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDecorate checks frame metadata and removal after the wrapped function returns.
func TestDecorate(t *testing.T) {
	callstack.SetDefaultStack(callstack.New())
	assert.Equal(t, 0, callstack.DefaultStack().Len())

	var (
		innerLen   int
		innerFrame *callstack.Frame
	)

	// Capture the frame while it is still on the stack.
	decorated := callstack.Decorate("testTarget", func() {
		innerLen = callstack.DefaultStack().Len()

		frames := callstack.DefaultStack().Frames()

		if len(frames) > 0 {
			innerFrame = frames[len(frames)-1]
		}
	})

	decorated()

	assert.Equal(t, 1, innerLen)
	assertDecoratorFrame(t, innerFrame)
	assert.Equal(t, 0, callstack.DefaultStack().Len())
}

// TestDecorate_Nested checks that nested wrappers retain their call order.
func TestDecorate_Nested(t *testing.T) {
	callstack.SetDefaultStack(callstack.New())

	var nestedFrames []*callstack.Frame

	// Snapshot both frames before either wrapper exits.
	inner := callstack.Decorate("innerFunc", func() {
		nestedFrames = callstack.DefaultStack().Frames()
	})

	outer := callstack.Decorate("outerFunc", func() {
		inner()
	})

	outer()

	// The outer frame remains below the inner frame until both calls return.
	require.Len(t, nestedFrames, 2)
	assert.Equal(t, "outerFunc", nestedFrames[0].Function)
	assert.Equal(t, "innerFunc", nestedFrames[1].Function)
	assert.Equal(t, 0, callstack.DefaultStack().Len())
}

// TestDecorateErr checks error propagation and frame removal.
func TestDecorateErr(t *testing.T) {
	callstack.SetDefaultStack(callstack.New())

	expectedErr := io.EOF

	var innerLen int

	// The stack is populated even when the wrapped function returns an error.
	decorated := callstack.DecorateErr("failingFunc", func() error {
		innerLen = callstack.DefaultStack().Len()
		return expectedErr
	})

	err := decorated()
	// The exact error from the wrapped function is returned unchanged.
	assert.Equal(t, expectedErr, err)
	assert.Equal(t, 1, innerLen)
	assert.Equal(t, 0, callstack.DefaultStack().Len())
}

// TestDecorateContext checks context stack creation and cleanup.
func TestDecorateContext(t *testing.T) {
	var (
		capturedStack *callstack.CallStack
		stackDepth    int
	)

	// Save the attached stack so it can also be inspected after the call.
	decorated := callstack.DecorateContext("contextFunc", func(ctx context.Context) error {
		capturedStack = callstack.FromContext(ctx)
		if capturedStack != nil {
			stackDepth = capturedStack.Len()
		}

		return nil
	})

	err := decorated(t.Context())
	require.NoError(t, err)
	require.NotNil(t, capturedStack)
	assert.Equal(t, 1, stackDepth)
	assert.Equal(t, 0, capturedStack.Len())
}

// TestDecorateContext_Nested checks propagation through nested wrappers.
func TestDecorateContext_Nested(t *testing.T) {
	var innerFrames []*callstack.Frame

	// The child receives the same stack with both frames attached.
	inner := callstack.DecorateContext("childFunc", func(ctx context.Context) error {
		cs := callstack.FromContext(ctx)
		require.NotNil(t, cs)

		innerFrames = cs.Frames()

		return nil
	})

	outer := callstack.DecorateContext("parentFunc", func(ctx context.Context) error {
		return inner(ctx)
	})

	err := outer(t.Context())
	require.NoError(t, err)
	require.Len(t, innerFrames, 2)
	assert.Equal(t, "parentFunc", innerFrames[0].Function)
	assert.Equal(t, "childFunc", innerFrames[1].Function)
}

// assertDecoratorFrame checks the captured function and its caller location.
func assertDecoratorFrame(t *testing.T, frame *callstack.Frame) {
	t.Helper()

	require.NotNil(t, frame)
	assert.Equal(t, "testTarget", frame.Function)
	assert.Contains(t, frame.Package, "callstack")
	assert.Contains(t, frame.File, "decorator_test.go")
	assert.Positive(t, frame.Line)
}
