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

func TestSignalDropsOnceThenReraises(t *testing.T) {
	notifier := &fakeSignalNotifier{}
	raised := make(chan os.Signal, 1)
	drops := 0
	session := newSignalSession(countDrop(&drops), notifier.notify, captureSignal(raised))
	registerSessionCleanup(t, session)
	notifier.send(syscall.SIGTERM)
	assertSignalReraised(t, notifier, raised)
	require.Equal(t, 1, drops)
	require.NoError(t, session.Close(t.Context()))
	require.Equal(t, 1, drops)
}

func TestSessionCloseIsIdempotentAndNilSafe(t *testing.T) {
	notifier := &fakeSignalNotifier{}
	drops := 0
	session := newSignalSession(countDrop(&drops), notifier.notify, nil)
	registerSessionCleanup(t, session)
	require.NoError(t, session.Close(t.Context()))
	require.NoError(t, session.Close(t.Context()))
	require.NoError(t, (*Session)(nil).Close(t.Context()))
	require.Equal(t, 1, drops)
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
