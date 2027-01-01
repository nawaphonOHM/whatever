// This is the text that must appear at the top of source files.

//go:build testcontainers

package mongodb_test

import (
	"context"
	"log"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/mongodb"
)

type (
	// The document used for integration CRUD operations.
	testDoc struct {
		ID    string `bson:"_id,omitempty"`
		Key   string `bson:"key"`
		Value string `bson:"value"`
	}
)

const (
	// The database initialized by the shared container.
	testDBName = "integration_test_db"
	// The shared container's root username.
	testUser = "testuser"
	// The shared container's root password.
	testPass = "testpass"
	// The collection used by CRUD tests.
	testColName = "test_collection"
)

var (
	// The container is started once for the integration test suite.
	sharedContainer *mongodb.Container
	// The initialization error records failures to start the shared container.
	errInit error
)

func TestMain(m *testing.M) {
	errInit = setupSharedContainer()

	defer teardownSharedContainer()

	m.Run()
}

// setupSharedContainer starts the container shared by integration tests.
func setupSharedContainer() error {
	ctx := context.Background()

	var err error

	dbOpt := mongodb.WithDatabase(testDBName)
	uOpt, pOpt := mongodb.WithUsername(testUser), mongodb.WithPassword(testPass)

	sharedContainer, err = mongodb.Run(ctx, dbOpt, uOpt, pOpt)

	return err
}

// teardownSharedContainer stops the shared container after the suite.
func teardownSharedContainer() {
	if sharedContainer == nil {
		return
	}

	err := sharedContainer.Terminate(context.Background())
	if err != nil {
		log.Printf("failed to terminate container: %v", err)
	}
}

// requireSharedReady verifies the suite's shared container was started.
func requireSharedReady(t *testing.T) {
	t.Helper()
	require.NoErrorf(t, errInit, "shared container failed to initialize")
	require.NotNilf(t, sharedContainer, "shared container is nil")
}
