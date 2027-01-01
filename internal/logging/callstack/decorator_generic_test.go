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
	// The value returned by the generic decorator test.
	testGeneric42 = 42
	// The value returned by the context decorator test.
	testGeneric100 = 100
	// The number of concurrent context decorator calls.
	testWorkers30 = 30
)

// TestGenericDecorators checks values and errors returned by all generic wrappers.
func TestGenericDecorators(t *testing.T) {
	callstack.SetDefaultStack(callstack.New())
	t.Run("DecorateFunc", testDecorateFunc)
	t.Run("DecorateFuncErr", testDecorateFuncErr)
	t.Run("DecorateContextFunc", testDecorateContextFunc)
	t.Run("DecorateCtx", testDecorateCtx)
}

// TestDecorateContext_Concurrency checks independently created context stacks.
func TestDecorateContext_Concurrency(t *testing.T) {
	var wg sync.WaitGroup

	for range testWorkers30 {
		wg.Go(func() {
			fn := callstack.DecorateContext("concurTask", func(ctx context.Context) error {
				cs := callstack.FromContext(ctx)
				require.NotNil(t, cs)
				assert.Equal(t, 1, cs.Len())

				return nil
			})
			require.NoError(t, fn(t.Context()))
		})
	}

	wg.Wait()
}

// testDecorateFunc exercises the generic value decorator.
func testDecorateFunc(t *testing.T) {
	f1 := callstack.DecorateFunc("calc", func() int {
		assert.Equal(t, 1, callstack.DefaultStack().Len())

		return testGeneric42
	})
	assert.Equal(t, testGeneric42, f1())
	assert.Equal(t, 0, callstack.DefaultStack().Len())
}

// testDecorateFuncErr exercises the generic value and error decorator.
func testDecorateFuncErr(t *testing.T) {
	f2 := callstack.DecorateFuncErr("fetch", func() (string, error) {
		assert.Equal(t, 1, callstack.DefaultStack().Len())

		return "val", nil
	})
	val, err := f2()
	require.NoError(t, err)
	assert.Equal(t, "val", val)
	assert.Equal(t, 0, callstack.DefaultStack().Len())
}

// testDecorateContextFunc exercises the generic context and error decorator.
func testDecorateContextFunc(t *testing.T) {
	f3 := callstack.DecorateContextFunc("ctxFetch", func(ctx context.Context) (int, error) {
		cs := callstack.FromContext(ctx)
		require.NotNil(t, cs)
		assert.Equal(t, 1, cs.Len())

		return testGeneric100, nil
	})
	num, err := f3(t.Context())
	require.NoError(t, err)
	assert.Equal(t, testGeneric100, num)
}

// testDecorateCtx exercises the generic context value decorator.
func testDecorateCtx(t *testing.T) {
	f4 := callstack.DecorateCtx("ctxVal", func(ctx context.Context) string {
		cs := callstack.FromContext(ctx)
		require.NotNil(t, cs)
		assert.Equal(t, 1, cs.Len())

		return "result"
	})
	res := f4(t.Context())
	assert.Equal(t, "result", res)
}
