// This is the text that must appear at the top of source files.

package rest

import (
	"testing"
	"time"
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
