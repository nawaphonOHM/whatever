// This is the text that must appear at the top of source files.

package ddl

import (
	"context"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type (
	// Signal context key identifies the caller value retained by signal cleanup.
	signalContextKey struct{}

	// Signal cleanup context captures the context used for signal-triggered cleanup.
	signalCleanupContext struct {
		value       any
		err         error
		deadline    time.Time
		hasDeadline bool
	}
)

func TestSignalDropsOnceThenReraises(t *testing.T) {
	notifier := &fakeSignalNotifier{}
	raised := make(chan os.Signal, 1)
	drops := 0
	session := newSignalSession(t.Context(), countDrop(&drops), notifier.notify, captureSignal(raised))
	registerSessionCleanup(t, session)
	notifier.send(syscall.SIGTERM)
	assertSignalReraised(t, notifier, raised)
	require.Equal(t, 1, drops)
	require.NoError(t, session.Close(t.Context()))
	require.Equal(t, 1, drops)
}

func TestSignalCleanupUsesDetachedCallerContextAndTimeout(t *testing.T) {
	ctx, cancel := context.WithCancel(context.WithValue(t.Context(), signalContextKey{}, "request-id"))
	cancel()
	require.ErrorIs(t, ctx.Err(), context.Canceled)

	assertSignalCleanupUsesDetachedContext(t, ctx)
}

func TestSessionCloseIsIdempotentAndNilSafe(t *testing.T) {
	notifier := &fakeSignalNotifier{}
	drops := 0
	session := newSignalSession(t.Context(), countDrop(&drops), notifier.notify, nil)
	registerSessionCleanup(t, session)
	require.NoError(t, session.Close(t.Context()))
	require.NoError(t, session.Close(t.Context()))
	require.NoError(t, (*Session)(nil).Close(t.Context()))
	require.Equal(t, 1, drops)
}

// assertSignalCleanupUsesDetachedContext checks values and the cleanup deadline.
func assertSignalCleanupUsesDetachedContext(t *testing.T, ctx context.Context) {
	t.Helper()

	notifier := &fakeSignalNotifier{}
	raised := make(chan os.Signal, 1)
	cleanup := &signalCleanupContext{}
	session := newSignalSession(ctx, func(cleanupCtx context.Context) error {
		cleanup.capture(cleanupCtx)

		return nil
	}, notifier.notify, captureSignal(raised))
	registerDetachedSessionCleanup(ctx, t, session)

	notifier.send(syscall.SIGTERM)
	assertSignalReraised(t, notifier, raised)
	assertSignalCleanupContext(t, cleanup)
}

// registerDetachedSessionCleanup closes the session without the test's cancellation.
func registerDetachedSessionCleanup(ctx context.Context, t *testing.T, session *Session) {
	t.Helper()

	cleanupCtx := context.WithoutCancel(ctx)
	t.Cleanup(func() {
		err := session.Close(cleanupCtx)
		if err != nil {
			t.Errorf("close DDL session: %v", err)
		}
	})
}

// capture records the context supplied to signal-triggered cleanup.
func (sc *signalCleanupContext) capture(ctx context.Context) {
	sc.value = ctx.Value(signalContextKey{})
	sc.err = ctx.Err()
	sc.deadline, sc.hasDeadline = ctx.Deadline()
}

// assertSignalCleanupContext checks values and the independent cleanup deadline.
func assertSignalCleanupContext(t *testing.T, cleanup *signalCleanupContext) {
	t.Helper()

	require.Equal(t, "request-id", cleanup.value)
	require.NoError(t, cleanup.err)
	require.True(t, cleanup.hasDeadline)

	remaining := time.Until(cleanup.deadline)
	require.Positive(t, remaining)
	require.LessOrEqual(t, remaining, signalDropTimeout)
}

// countDrop returns a cleanup function that increments the supplied count.
func countDrop(count *int) func(context.Context) error {
	return func(context.Context) error {
		(*count)++
		return nil
	}
}

// captureSignal returns a raiser that forwards signals to a test channel.
func captureSignal(raised chan<- os.Signal) signalRaiser {
	return func(received os.Signal) error {
		raised <- received
		return nil
	}
}

// assertSignalReraised checks signal registration and delivery of SIGTERM.
func assertSignalReraised(t *testing.T, notifier *fakeSignalNotifier, raised <-chan os.Signal) {
	t.Helper()

	received := awaitSignal(t, raised)
	require.Equal(t, syscall.SIGTERM, received)
	require.Equal(t, []os.Signal{os.Interrupt, syscall.SIGTERM}, notifier.registered)
}

// awaitSignal waits for a re-raised signal or fails after a timeout.
func awaitSignal(t *testing.T, raised <-chan os.Signal) os.Signal {
	t.Helper()

	select {
	case received := <-raised:
		return received
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for signal re-raise")

		return nil
	}
}
