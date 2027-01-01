// This is the text that must appear at the top of source files.

package mongodb_test

import (
	"context"
	"errors"
	"testing"

	internalmongodb "github.com/nawaphonOHM/whatever/v3/internal/testcontainers/mongodb"
	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/mongodb"
	"github.com/stretchr/testify/assert"
)

func TestConstantsAndErrors(t *testing.T) {
	assertSentinelErrors(t)
	assertConstants(t)
}

func TestNilContainer_Methods(t *testing.T) {
	var c *mongodb.Container

	ctx := t.Context()
	// False positive: these nil-receiver calls are intentional nil-safety coverage;
	// proof: TestNilContainer_Methods in container_test.go.
	testNilEndpoints(ctx, t, c)
	testNilBridges(ctx, t, c)
}

func TestNilContainer_Getters(t *testing.T) {
	var c *mongodb.Container

	// False positive: these nil-receiver calls are intentional nil-safety coverage;
	// proof: TestNilContainer_Getters in container_test.go.
	testNilGettersStrings(t, c)

	if c.RawContainer() != nil {
		t.Error("expected nil RawContainer on nil container")
	}
}

func TestRun_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	c, err := mongodb.Run(ctx)
	if err == nil {
		t.Error("expected error when running with canceled context")
	}

	if c != nil {
		t.Error("expected nil container on error")
	}
}

// assertConstants checks the exposed container defaults.
func assertConstants(t *testing.T) {
	t.Helper()
	assert.Equal(t, "mongo:6", mongodb.DefaultImage)
	assert.Equal(t, "27017/tcp", mongodb.DefaultPort)
}

// assertSentinelErrors checks that public errors alias the internal sentinels.
func assertSentinelErrors(t *testing.T) {
	t.Helper()

	assert.Same(t, internalmongodb.ErrNilContainer, mongodb.ErrNilContainer)
	assert.Same(t, internalmongodb.ErrContainerNotRunning, mongodb.ErrContainerNotRunning)
}

// assertNilError checks the error from a nil receiver.
func assertNilError(t *testing.T, name string, err error) {
	t.Helper()

	if !errors.Is(err, mongodb.ErrNilContainer) {
		t.Errorf("%s expected ErrNilContainer, got %v", name, err)
	}
}

// testNilEndpoints checks endpoint methods on a nil receiver.
func testNilEndpoints(ctx context.Context, t *testing.T, container *mongodb.Container) {
	t.Helper()

	_, err := container.ConnectionString(ctx)
	assertNilError(t, "ConnectionString", err)

	_, err = container.Host(ctx)
	assertNilError(t, "Host", err)

	_, err = container.Port(ctx)
	assertNilError(t, "Port", err)
}

// testNilBridges checks configuration, client, and termination methods on a nil receiver.
func testNilBridges(ctx context.Context, t *testing.T, container *mongodb.Container) {
	t.Helper()

	_, err := container.Config(ctx)
	assertNilError(t, "Config", err)

	_, err = container.Client(ctx)
	assertNilError(t, "Client", err)
	assertNilError(t, "Terminate", container.Terminate(ctx))
}

// testNilGettersStrings checks the zero values returned by string getters.
func testNilGettersStrings(t *testing.T, c *mongodb.Container) {
	t.Helper()

	for _, val := range []string{c.Database(), c.Username(), c.Password(), c.ReplicaSet()} {
		if val != "" {
			t.Errorf("expected empty string getter, got %q", val)
		}
	}
}
