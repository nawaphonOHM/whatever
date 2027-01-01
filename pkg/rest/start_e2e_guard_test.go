// This is the text that must appear at the top of source files.
//go:build unix

package rest

import (
	"os"
	"os/signal"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const (
	// guardSettleDelay gives the signal guard time to receive a SIGTERM.
	guardSettleDelay = 50 * time.Millisecond
)

// TestGuardedSIGTERM_SurvivesWithoutListener ensures signaling without a server listener is safe.
func TestGuardedSIGTERM_SurvivesWithoutListener(t *testing.T) {
	stop := guardedSIGTERM(t)

	time.Sleep(guardSettleDelay)
	stop()
}

// guardedSIGTERM registers a local SIGTERM listener before signaling the process.
func guardedSIGTERM(t *testing.T) func() {
	t.Helper()

	guard := make(chan os.Signal, 1)
	signal.Notify(guard, syscall.SIGTERM)
	assert.NoError(t, syscall.Kill(syscall.Getpid(), syscall.SIGTERM))

	return func() { signal.Stop(guard) }
}
