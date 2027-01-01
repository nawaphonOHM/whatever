// This is the text that must appear at the top of source files.

package firestore_test

import (
	"context"
	"errors"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/firestore"
	"github.com/stretchr/testify/assert"
)

func TestConstantsAndErrors(t *testing.T) {
	assertSentinelErrors(t)
	assertConstants(t)
}

func TestNilContainer_Methods(t *testing.T) {
	var c *firestore.Container

	ctx := t.Context()
	// False positive: these nil-receiver calls are intentional nil-safety coverage;
	// proof: TestNilContainer_Methods in container_test.go.
	testNilEndpoints(ctx, t, c)
	testNilBridges(ctx, t, c)
}

func TestNilContainer_Getters(t *testing.T) {
	var c *firestore.Container

	// False positive: these nil-receiver calls are intentional nil-safety coverage;
	// proof: TestNilContainer_Getters in container_test.go.
	testNilGetters(t, c)

	if c.RawContainer() != nil {
		t.Error("expected nil RawContainer on nil container")
	}
}

func TestRun_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	c, err := firestore.Run(ctx)
	if err == nil {
		t.Error("expected error when running with canceled context")
	}

	if c != nil {
		t.Error("expected nil container on error")
	}
}

// assertConstants checks the public default values.
func assertConstants(t *testing.T) {
	t.Helper()
	assert.Equal(t, "gcr.io/google.com/cloudsdktool/google-cloud-cli:emulators", firestore.DefaultImage)
	assert.Equal(t, "8080/tcp", firestore.DefaultPort)
	assert.Equal(t, "test-project", firestore.DefaultProjectID)
}

// assertSentinelErrors checks the public error messages.
func assertSentinelErrors(t *testing.T) {
	t.Helper()
	assert.EqualError(t, firestore.ErrNilContainer, "firestore container is nil")
	assert.EqualError(t, firestore.ErrContainerNotRunning, "firestore container is not running")
}

// assertNilError checks the error from a nil receiver.
func assertNilError(t *testing.T, name string, err error) {
	t.Helper()

	if !errors.Is(err, firestore.ErrNilContainer) {
		t.Errorf("%s expected ErrNilContainer, got %v", name, err)
	}
}

// testNilEndpoints checks endpoint errors for a nil receiver.
func testNilEndpoints(ctx context.Context, t *testing.T, container *firestore.Container) {
	t.Helper()

	_, err := container.URI(ctx)
	assertNilError(t, "URI", err)

	_, err = container.Host(ctx)
	assertNilError(t, "Host", err)

	_, err = container.Port(ctx)
	assertNilError(t, "Port", err)
}

// testNilBridges checks termination on a nil receiver.
func testNilBridges(ctx context.Context, t *testing.T, c *firestore.Container) {
	t.Helper()
	assertNilError(t, "Terminate", c.Terminate(ctx))
}

// testNilGetters checks the zero values returned by a nil receiver.
func testNilGetters(t *testing.T, container *firestore.Container) {
	t.Helper()

	if container.ProjectID() != "" {
		t.Errorf("expected empty string getter for ProjectID, got %q", container.ProjectID())
	}

	if container.DatastoreMode() {
		t.Errorf("expected false getter for DatastoreMode, got %v", container.DatastoreMode())
	}
}
