// This is the text that must appear at the top of source files.

//go:build testcontainers

package firestore_test

import (
	"context"
	"fmt"
	"log"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/firestore"
)

const (
	// The project ID identifies the shared emulator project.
	testProjectID = "test-firestore-project"
)

var (
	// The container is started once for the shared integration tests.
	sharedContainer *firestore.Container
	// The initialization error records any failure to start the shared emulator.
	errInit error
)

func TestMain(m *testing.M) {
	errInit = setupSharedContainer()

	defer teardownSharedContainer()

	m.Run()
}

// setupSharedContainer starts the emulator shared by integration tests.
func setupSharedContainer() error {
	ctx := context.Background()

	var err error

	sharedContainer, err = firestore.Run(ctx, firestore.WithProjectID(testProjectID))
	if err != nil {
		return fmt.Errorf("start shared Firestore container: %w", err)
	}

	return nil
}

// teardownSharedContainer stops the shared emulator if it started.
func teardownSharedContainer() {
	if sharedContainer == nil {
		return
	}

	err := sharedContainer.Terminate(context.Background())
	if err != nil {
		log.Printf("failed to terminate container: %v", err)
	}
}

// requireSharedReady fails a test if the shared emulator did not start.
func requireSharedReady(t *testing.T) {
	t.Helper()
	require.NoErrorf(t, errInit, "shared container failed to initialize")
	require.NotNilf(t, sharedContainer, "shared container is nil")
}
