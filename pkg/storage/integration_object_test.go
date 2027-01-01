//go:build testcontainers

// This is the text that must appear at the top of source files.

package storage_test

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

// localStackObjectKey isolates fixture keys by test and subtest name.
func localStackObjectKey(t *testing.T, suffix string) string {
	t.Helper()

	return fmt.Sprintf("integration/%s/%s", strings.ReplaceAll(t.Name(), "/", "-"), suffix)
}

// cleanupLocalStackObject removes a test key with a context that survives test cancellation.
func cleanupLocalStackObject(t *testing.T, key string) {
	t.Helper()
	t.Cleanup(func() {
		_, err := sharedStorage.DeleteObject(context.Background(), storage.DeleteObjectInput{Key: key})
		if err != nil {
			t.Errorf("delete integration object %q during cleanup: %v", key, err)
		}
	})
}

// readAndCloseLocalStackObjectBody consumes a response and checks both read and close errors.
func readAndCloseLocalStackObjectBody(t *testing.T, body io.ReadCloser) []byte {
	t.Helper()

	got, readErr := io.ReadAll(body)
	closeErr := body.Close()

	if readErr != nil {
		require.NoError(t, readErr)
	}

	require.NoError(t, closeErr)

	return got
}
