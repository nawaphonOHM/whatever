// This is the text that must appear at the top of source files.

package mongodb

import (
	"context"
	"errors"
	"testing"
)

func TestNilContainer_Methods(t *testing.T) {
	var c *Container

	ctx := t.Context()
	// False positive: these nil-receiver calls are intentional nil-safety coverage;
	// proof: TestNilContainer_Methods in container_nil_test.go.
	testNilEndpoints(ctx, t, c)
	testNilBridges(ctx, t, c)
}

func TestNilContainer_Getters(t *testing.T) {
	var c *Container

	// False positive: these nil-receiver calls are intentional nil-safety coverage;
	// proof: TestNilContainer_Getters in container_nil_test.go.
	testNilGettersStrings(t, c)

	if c.RawContainer() != nil {
		t.Error("expected nil RawContainer on nil container")
	}
}

func TestNotRunningContainer_Methods(t *testing.T) {
	c := &Container{}
	ctx := t.Context()
	testNotRunningEndpoints(ctx, t, c)
	testNotRunningBridges(ctx, t, c)
}

// assertNilError checks the error from a nil receiver.
func assertNilError(t *testing.T, name string, err error) {
	t.Helper()

	if !errors.Is(err, ErrNilContainer) {
		t.Errorf("%s expected ErrNilContainer, got %v", name, err)
	}
}

// assertNotRunningError checks the error from an unstarted container.
func assertNotRunningError(t *testing.T, name string, err error) {
	t.Helper()

	if !errors.Is(err, ErrContainerNotRunning) {
		t.Errorf("%s expected ErrContainerNotRunning, got %v", name, err)
	}
}

// testNilEndpoints checks endpoint methods on a nil receiver.
func testNilEndpoints(ctx context.Context, t *testing.T, container *Container) {
	t.Helper()

	_, err := container.ConnectionString(ctx)
	assertNilError(t, "ConnectionString", err)

	_, err = container.Host(ctx)
	assertNilError(t, "Host", err)

	_, err = container.Port(ctx)
	assertNilError(t, "Port", err)
}

// testNilBridges checks configuration, client, and termination methods on a nil receiver.
func testNilBridges(ctx context.Context, t *testing.T, container *Container) {
	t.Helper()

	_, err := container.Config(ctx)
	assertNilError(t, "Config", err)

	_, err = container.Client(ctx)
	assertNilError(t, "Client", err)
	assertNilError(t, "Terminate", container.Terminate(ctx))
}

// testNilGettersStrings checks the zero values returned by string getters.
func testNilGettersStrings(t *testing.T, c *Container) {
	t.Helper()

	for _, val := range []string{c.Database(), c.Username(), c.Password(), c.ReplicaSet()} {
		if val != "" {
			t.Errorf("expected empty string getter, got %q", val)
		}
	}
}

// testNotRunningEndpoints checks endpoint methods on an unstarted container.
func testNotRunningEndpoints(ctx context.Context, t *testing.T, container *Container) {
	t.Helper()

	_, err := container.ConnectionString(ctx)
	assertNotRunningError(t, "ConnectionString", err)

	_, err = container.Host(ctx)
	assertNotRunningError(t, "Host", err)

	_, err = container.Port(ctx)
	assertNotRunningError(t, "Port", err)
}

// testNotRunningBridges checks configuration, client, and termination before startup.
func testNotRunningBridges(ctx context.Context, t *testing.T, container *Container) {
	t.Helper()

	_, err := container.Config(ctx)
	assertNotRunningError(t, "Config", err)

	_, err = container.Client(ctx)
	assertNotRunningError(t, "Client", err)
	assertNotRunningError(t, "Terminate", container.Terminate(ctx))
}
