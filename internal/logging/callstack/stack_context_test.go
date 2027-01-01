/*
This is the text that must appear at the top of source files.
*/

package callstack_test

import (
	"context"
	"sync"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// The number of simultaneous stack workers.
	testWorkers = 20
	// The number of operations per worker.
	testIterations = 50
)

// TestCallStack_Concurrency exercises simultaneous stack readers and writers.
func TestCallStack_Concurrency(t *testing.T) {
	t.Helper()

	cs := callstack.New()

	var wg sync.WaitGroup

	for i := range testWorkers {
		wg.Go(func() {
			runStackWorker(cs, i)
		})
	}

	wg.Wait()
}

// TestCallStack_ContextHelpers checks missing, attached, and newly created stacks.
func TestCallStack_ContextHelpers(t *testing.T) {
	assertEmptyContexts(t)
	assertAttachedContext(t)
	assertCreatedContext(t)
}

// TestCallStack_NilContext checks the documented nil-context fallback.
func TestCallStack_NilContext(t *testing.T) {
	var nilContext context.Context

	assert.Nil(t, callstack.FromContext(nilContext))

	stack := callstack.New()
	ctx := callstack.WithCallStack(nilContext, stack)
	assert.Same(t, stack, callstack.FromContext(ctx))

	ctx, stack = callstack.EnsureContext(nilContext)
	require.NotNil(t, stack)
	assert.Same(t, stack, callstack.FromContext(ctx))
}

// TestCallStack_NilReceiverSafety checks that a nil stack can be read and updated safely.
func TestCallStack_NilReceiverSafety(t *testing.T) {
	var cs *callstack.CallStack

	cs.Push(&callstack.Frame{Function: "noop"})
	assert.Equal(t, 0, cs.Len())

	_, ok := cs.Pop()
	assert.False(t, ok)
	assert.Nil(t, cs.Frames())
	assert.Nil(t, cs.Clone())
}

// runStackWorker exercises simultaneous stack operations.
func runStackWorker(cs *callstack.CallStack, workerID int) {
	for j := range testIterations {
		cs.Push(&callstack.Frame{Function: "concur", Line: workerID*testIterations + j})

		_ = cs.Frames()
		_ = cs.Len()
		_ = cs.String()
		_, _ = cs.Pop()
	}
}

// assertEmptyContexts checks contexts without attached stacks.
func assertEmptyContexts(t *testing.T) {
	t.Helper()

	for _, newContext := range []func() context.Context{context.TODO, context.Background} {
		assert.Nil(t, callstack.FromContext(newContext()))
	}
}

// assertAttachedContext checks that an attached stack is reused.
func assertAttachedContext(t *testing.T) {
	t.Helper()

	cs := callstack.New()
	ctx := callstack.WithCallStack(t.Context(), cs)
	assert.Equal(t, cs, callstack.FromContext(ctx))

	ctx2, cs2 := callstack.EnsureContext(ctx)
	assert.Equal(t, cs, cs2)
	assert.Equal(t, ctx, ctx2)
}

// assertCreatedContext checks that a missing stack is created and attached.
func assertCreatedContext(t *testing.T) {
	t.Helper()

	ctx, cs := callstack.EnsureContext(t.Context())
	require.NotNil(t, cs)
	assert.Equal(t, cs, callstack.FromContext(ctx))
}
