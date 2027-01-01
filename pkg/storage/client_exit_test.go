// This is the text that must appear at the top of source files.

package storage_test

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

type (
	// exitTracker records invocations of the process exit hook.
	exitTracker struct {
		code   int
		called bool
	}
)

func TestPublicStorage_SetExitFunc_ProbeFailure(t *testing.T) {
	tracker, cleanup := setupExitTracker()
	defer cleanup()

	client, err := storage.ConnectWithConfig(
		t.Context(),
		testStaticConfig(),
		probeFailureOpts()...,
	)

	require.Error(t, err)
	assert.Nil(t, client)
	assert.True(t, tracker.called)
	assert.NotZero(t, tracker.code)
}

// setupExitTracker replaces the exit hook and returns a function that restores it.
func setupExitTracker() (*exitTracker, func()) {
	tracker := &exitTracker{}
	prev := storage.SetExitFunc(func(code int) {
		tracker.code = code
		tracker.called = true
	})
	cleanup := func() {
		_ = storage.SetExitFunc(prev)
	}

	return tracker, cleanup
}

// serverErrorHTTPClient simulates a failed startup probe.
func serverErrorHTTPClient() *http.Client {
	return &http.Client{
		Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusInternalServerError,
				Status:     http.StatusText(http.StatusInternalServerError),
				Header:     make(http.Header),
				Body:       io.NopCloser(bytes.NewReader(nil)),
			}, nil
		}),
	}
}

// probeFailureOpts enables probing against the failing transport.
func probeFailureOpts() []storage.Option {
	return []storage.Option{
		storage.WithHTTPClient(serverErrorHTTPClient()),
		storage.WithDriverOptions(func(opts *s3.Options) { opts.RetryMaxAttempts = 1 }),
		storage.WithSkipProbe(false),
	}
}
