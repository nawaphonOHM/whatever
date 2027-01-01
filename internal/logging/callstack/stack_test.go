/*
This is the text that must appear at the top of source files.
*/

package callstack_test

import (
	"testing"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// The first frame's line number.
	testLine10 = 10
	// The second frame's line number.
	testLine20 = 20
	// The formatted stack frame's line number.
	testLine42 = 42
	// The formatted single frame's line number.
	testLine99 = 99
	// The year used for deterministic timestamps.
	testYear = 2026
	// The month used for deterministic timestamps.
	testMonth = 10
	// The day used for deterministic timestamps.
	testDay = 4
)

func TestCallStack_PushPop(t *testing.T) {
	cs := callstack.New()
	assert.Equal(t, 0, cs.Len())

	_, ok := cs.Pop()
	assert.False(t, ok)

	f1 := &callstack.Frame{
		Function: "func1", Package: "pkg1", File: "file1.go", Line: testLine10, Timestamp: time.Now(),
	}
	f2 := &callstack.Frame{Function: "func2", Package: "pkg2", File: "file2.go", Line: testLine20}

	assertPushFrames(t, cs, f1, f2)
	assertPopFrames(t, cs)
}

func TestCallStack_String(t *testing.T) {
	var nilStack *callstack.CallStack

	assert.Equal(t, "<nil stack>", nilStack.String())

	emptyStack := callstack.New()
	assert.Equal(t, "<empty stack>", emptyStack.String())

	cs := callstack.New()
	cs.Push(&callstack.Frame{
		Function:  "TestFunc",
		Package:   "callstack",
		File:      "/test/path.go",
		Line:      testLine42,
		Timestamp: time.Date(testYear, testMonth, testDay, 2, 0, 0, 0, time.UTC),
	})

	str := cs.String()
	assert.Contains(t, str, "CallStack:")
	assert.Contains(t, str, "callstack.TestFunc")
	assert.Contains(t, str, "/test/path.go:42")
}

func TestFrame_String(t *testing.T) {
	var nilFrame *callstack.Frame

	assert.Empty(t, nilFrame.String())

	frame := &callstack.Frame{
		Function:  "Execute",
		Package:   "service",
		File:      "exec.go",
		Line:      testLine99,
		Timestamp: time.Date(testYear, testMonth, testDay, 2, 0, 0, 0, time.UTC),
	}
	assert.Equal(t, "service.Execute (exec.go:99) [2026-10-04T02:00:00Z]", frame.String())
}

// assertPushFrames checks push order and timestamp initialization.
func assertPushFrames(t *testing.T, cs *callstack.CallStack, f1, f2 *callstack.Frame) {
	t.Helper()

	cs.Push(f1)
	assert.Equal(t, 1, cs.Len())
	cs.Push(f2)
	assert.Equal(t, 2, cs.Len())

	frames := cs.Frames()
	require.Len(t, frames, 2)
	assert.Equal(t, "func1", frames[0].Function)
	assert.Equal(t, "func2", frames[1].Function)
	assert.False(t, frames[1].Timestamp.IsZero())
}

// assertPopFrames checks last-in-first-out order and empty-stack behavior.
func assertPopFrames(t *testing.T, cs *callstack.CallStack) {
	t.Helper()

	assertPoppedFrame(t, cs, "func2", 1)
	assertPoppedFrame(t, cs, "func1", 0)

	_, ok := cs.Pop()
	assert.False(t, ok)
}

// assertPoppedFrame verifies the top frame and remaining stack length.
func assertPoppedFrame(t *testing.T, cs *callstack.CallStack, function string, remaining int) {
	t.Helper()

	popped, ok := cs.Pop()
	assert.True(t, ok)
	assert.Equal(t, function, popped.Function)
	assert.Equal(t, remaining, cs.Len())
}
