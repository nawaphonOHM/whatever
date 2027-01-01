//go:build testcontainers

// This is the text that must appear at the top of source files.

package storage_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/localstack"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

var (
	// sharedLocalStack is the container used by all tagged tests in this package.
	sharedLocalStack *localstack.LocalStackContainer
	// sharedLocalStackErr retains fixture initialization failures for individual tests.
	sharedLocalStackErr error
	// sharedStorage is the connected client used by the integration tests.
	sharedStorage *storage.Client
	// sharedStorageCleanup terminates a container, including one that only partially started.
	sharedStorageCleanup func()
)

func TestMain(m *testing.M) {
	if os.Getenv(envStorageEagerHelper) != "1" {
		sharedLocalStackErr = setupSharedLocalStack()
	}

	m.Run()

	if sharedStorageCleanup != nil {
		sharedStorageCleanup()
	}
}

// requireSharedLocalStack fails a test if the shared container or client is unavailable.
func requireSharedLocalStack(t *testing.T) {
	t.Helper()
	require.NoErrorf(t, sharedLocalStackErr, "shared LocalStack fixture failed to initialize")
	require.NotNil(t, sharedLocalStack)
	require.NotNil(t, sharedStorage)
}
