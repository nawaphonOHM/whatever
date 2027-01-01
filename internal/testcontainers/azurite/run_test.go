// This is the text that must appear at the top of source files.

package azurite

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcazurite "github.com/testcontainers/testcontainers-go/modules/azure/azurite"
)

type (
	// The capture records the arguments passed to a test runner.
	runCapture struct {
		image       string
		customizers []testcontainers.ContainerCustomizer
	}

	// The outcome holds the results of a simulated startup failure.
	runOutcome struct {
		container  *Container
		err        error
		startupErr error
		fake       *fakeTestcontainer
	}

	// The runner has the signature of the injected container runner.
	azuriteRunner func(
		context.Context,
		string,
		...testcontainers.ContainerCustomizer,
	) (*tcazurite.Container, error)
)

var (
	// The startup error simulates failure after the container has started.
	errTestStartup = errors.New("startup failed")
)

func TestRunCleansUpPartiallyStartedContainer(t *testing.T) {
	startupErr := errTestStartup
	fake := &fakeTestcontainer{running: true}
	raw := &tcazurite.Container{Container: fake}
	state := runCapture{}
	runner := newTestRunner(raw, startupErr, &state)
	container, err := runWithRunner(
		t.Context(),
		runner,
		WithImage("custom-azurite:1"),
		WithEnv("KEY", "VALUE"),
	)
	assertRunFailedAndCleaned(t, runOutcome{
		container:  container,
		err:        err,
		startupErr: startupErr,
		fake:       fake,
	}, state)
}

// newTestRunner captures startup arguments and returns a predetermined result.
func newTestRunner(raw *tcazurite.Container, startupErr error, state *runCapture) azuriteRunner {
	return func(
		ctx context.Context,
		image string,
		customizers ...testcontainers.ContainerCustomizer,
	) (*tcazurite.Container, error) {
		// A canceled context prevents the simulated startup.
		err := ctx.Err()
		if err != nil {
			return nil, fmt.Errorf("start fake container: %w", err)
		}

		state.image = image
		state.customizers = customizers

		return raw, startupErr
	}
}

// assertRunFailedAndCleaned verifies error propagation, cleanup, and startup options.
func assertRunFailedAndCleaned(t *testing.T, outcome runOutcome, state runCapture) {
	t.Helper()
	require.Nil(t, outcome.container)
	require.ErrorIs(t, outcome.err, outcome.startupErr)
	assert.True(t, outcome.fake.terminateInvoked)
	assert.Equal(t, "custom-azurite:1", state.image)
	assert.Len(t, state.customizers, 1)
}
