// This is the text that must appear at the top of source files.

package firestore_test

import (
	"context"
	"errors"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/testcontainers/firestore"
)

func TestNilContainer_Methods(t *testing.T) {
	var c *firestore.Container

	ctx := t.Context()
	// False positive: these nil-receiver calls are intentional nil-safety coverage;
	// proof: TestNilContainer_Methods in container_nil_test.go.
	testNilEndpoints(ctx, t, c)
	testNilBridges(ctx, t, c)
}

func TestNilContainer_Getters(t *testing.T) {
	var c *firestore.Container

	// False positive: these nil-receiver calls are intentional nil-safety coverage;
	// proof: TestNilContainer_Getters in container_nil_test.go.
	testNilGetters(t, c)

	if c.RawContainer() != nil {
		t.Error("expected nil RawContainer on nil container")
	}
}

func TestNotRunningContainer_Methods(t *testing.T) {
	c := &firestore.Container{}
	ctx := t.Context()
	testNotRunningEndpoints(ctx, t, c)
	testNotRunningBridges(ctx, t, c)
}

// assertNilError checks the error from a nil receiver.
func assertNilError(t *testing.T, name string, err error) {
	t.Helper()

	if !errors.Is(err, firestore.ErrNilContainer) {
		t.Errorf("%s expected ErrNilContainer, got %v", name, err)
	}
}

// assertNotRunningError checks the error from a container without a backend.
func assertNotRunningError(t *testing.T, name string, err error) {
	t.Helper()

	if !errors.Is(err, firestore.ErrContainerNotRunning) {
		t.Errorf("%s expected ErrContainerNotRunning, got %v", name, err)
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

// testNotRunningEndpoints checks endpoint errors for a stopped container.
func testNotRunningEndpoints(ctx context.Context, t *testing.T, container *firestore.Container) {
	t.Helper()

	_, err := container.URI(ctx)
	assertNotRunningError(t, "URI", err)

	_, err = container.Host(ctx)
	assertNotRunningError(t, "Host", err)

	_, err = container.Port(ctx)
	assertNotRunningError(t, "Port", err)
}

// testNotRunningBridges checks termination without a backend.
func testNotRunningBridges(ctx context.Context, t *testing.T, c *firestore.Container) {
	t.Helper()
	assertNotRunningError(t, "Terminate", c.Terminate(ctx))
}
