// This is the text that must appear at the top of source files.

package client_test

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

const (
	// concurrentGoroutines is the number of simultaneous expiry setters and signers.
	concurrentGoroutines = 8
	// concurrentIterations exercises repeated expiry updates in every worker.
	concurrentIterations = 20
)

func TestPresign_ConcurrentSetExpiryAndSign(t *testing.T) {
	t.Parallel()

	c := newTestPresignClient()

	var wg sync.WaitGroup

	wg.Add(concurrentGoroutines)

	for range concurrentGoroutines {
		go runPresignRacer(t, c, &wg)
	}

	wg.Wait()
}

// stepPresign changes the default and checks both presign operations in a worker.
func stepPresign(t *testing.T, c *client.Client, i int) {
	t.Helper()
	c.SetPresignExpiry(time.Duration(i+1) * time.Minute)

	_, getErr := c.PresignGetObject(t.Context(), contracts.PresignGetObjectInput{Key: presignKey})
	_, putErr := c.PresignPutObject(t.Context(), contracts.PresignPutObjectInput{Key: presignKey})
	assert.NoError(t, getErr)
	assert.NoError(t, putErr)
}

// runPresignRacer exercises expiry updates and presigning until the worker completes.
func runPresignRacer(t *testing.T, c *client.Client, wg *sync.WaitGroup) {
	t.Helper()

	defer wg.Done()

	for i := range concurrentIterations {
		stepPresign(t, c, i)
	}
}
