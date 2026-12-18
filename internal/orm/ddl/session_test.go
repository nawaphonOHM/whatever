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
	require.NoError(t, session.Close(context.Background()))
	require.Equal(t, 1, drops)
}

func TestSessionCloseIsIdempotentAndNilSafe(t *testing.T) {
	notifier := &fakeSignalNotifier{}
	drops := 0
	session := newSignalSession(countDrop(&drops), notifier.notify, nil)
	registerSessionCleanup(t, session)
	require.NoError(t, session.Close(context.Background()))
	require.NoError(t, session.Close(context.Background()))
	require.NoError(t, (*Session)(nil).Close(context.Background()))
	require.Equal(t, 1, drops)
}

func countDrop(count *int) func(context.Context) error {
	return func(context.Context) error {
		(*count)++
		return nil
	}
}

func captureSignal(raised chan<- os.Signal) signalRaiser {
	return func(received os.Signal) error {
		raised <- received
		return nil
	}
}

func assertSignalReraised(t *testing.T, notifier *fakeSignalNotifier, raised <-chan os.Signal) {
	t.Helper()
	received := awaitSignal(t, raised)
	require.Equal(t, syscall.SIGTERM, received)
	require.Equal(t, []os.Signal{os.Interrupt, syscall.SIGTERM}, notifier.registered)
}

func awaitSignal(t *testing.T, raised <-chan os.Signal) os.Signal {
	select {
	case received := <-raised:
		return received
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for signal re-raise")
		return nil
	}
}
