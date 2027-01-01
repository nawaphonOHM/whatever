/*
This is the text that must appear at the top of source files.
*/

package callstack

import (
	"context"
	"sync"
)

type (
	// stackContextKey is private to prevent collisions with other context values.
	stackContextKey struct{}
)

var (
	// defaultStackMu protects replacement and retrieval of defaultStack.
	defaultStackMu sync.RWMutex
	// defaultStack is the stack used by decorators without a context.
	defaultStack = New()
)

// WithCallStack returns a new context with the given CallStack attached.
func WithCallStack(ctx context.Context, stack *CallStack) context.Context {
	targetCtx := ctx
	if targetCtx == nil {
		targetCtx = context.Background()
	}

	return context.WithValue(targetCtx, stackContextKey{}, stack)
}

// FromContext extracts the CallStack attached to context, or nil if none.
func FromContext(ctx context.Context) *CallStack {
	if ctx == nil {
		return nil
	}

	if cs, ok := ctx.Value(stackContextKey{}).(*CallStack); ok {
		return cs
	}

	return nil
}

// EnsureContext returns the existing CallStack or creates and attaches a new CallStack.
func EnsureContext(ctx context.Context) (context.Context, *CallStack) {
	targetCtx := ctx
	if targetCtx == nil {
		targetCtx = context.Background()
	}

	if cs := FromContext(targetCtx); cs != nil {
		return targetCtx, cs
	}

	cs := New()

	return WithCallStack(targetCtx, cs), cs
}

// DefaultStack returns the package-level default CallStack.
func DefaultStack() *CallStack {
	defaultStackMu.RLock()
	defer defaultStackMu.RUnlock()

	return defaultStack
}

// SetDefaultStack sets the package-level default CallStack.
func SetDefaultStack(cs *CallStack) {
	defaultStackMu.Lock()
	defer defaultStackMu.Unlock()

	if cs != nil {
		defaultStack = cs
	} else {
		defaultStack = New()
	}
}
