// This is the text that must appear at the top of source files.

//go:build testcontainers

package azurite_test

import (
	"context"
	"testing"
	"time"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/azurite"
)

const (
	// The cleanup timeout bounds fallback cleanup operations.
	cleanupTimeout = 30 * time.Second
)

// registerEmulatorCleanup registers fallback termination for a started emulator.
func registerEmulatorCleanup(t *testing.T, ctx context.Context, emulator *azurite.Container) func() {
	t.Helper()

	alreadyTerminated := false
	if emulator != nil {
		t.Cleanup(func() {
			cleanupEmulator(t, ctx, emulator, &alreadyTerminated)
		})
	}

	return func() {
		alreadyTerminated = true
	}
}

// cleanupEmulator terminates the emulator unless it was already removed.
func cleanupEmulator(t *testing.T, ctx context.Context, emulator *azurite.Container, alreadyTerminated *bool) {
	t.Helper()

	if *alreadyTerminated {
		return
	}

	cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)

	defer cleanupCancel()

	err := emulator.Terminate(cleanupCtx)
	if err != nil {
		t.Errorf("terminate Azurite container: %v", err)
	}
}

// registerS3ObjectCleanup deletes a test object even if the test fails early.
func registerS3ObjectCleanup(t *testing.T, ctx context.Context, client *storage.Client, names s3ResourceNames) {
	t.Helper()
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
		defer cleanupCancel()

		_, deleteErr := client.DeleteObject(cleanupCtx, storage.DeleteObjectInput{Bucket: names.bucket, Key: names.key})
		if deleteErr != nil {
			t.Errorf("delete S3 gateway test object during cleanup: %v", deleteErr)
		}
	})
}
