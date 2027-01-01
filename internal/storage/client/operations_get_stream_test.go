// This is the text that must appear at the top of source files.

package client_test

import (
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// ctxBody emulates a network body whose reads wait unless the request context ends first.
	ctxBody struct {
		done   <-chan struct{}
		chunks []string
		delay  time.Duration
	}
)

const (
	// shortRequestTimeout limits response headers without limiting body streaming.
	shortRequestTimeout = 100 * time.Millisecond
	// slowBodyDelay makes each body read exceed the request timeout.
	slowBodyDelay = 300 * time.Millisecond
	// maxStreamWait bounds the header timeout assertion.
	maxStreamWait = 5 * time.Second
)

// wait blocks for the body delay or until the request context ends.
func (b *ctxBody) wait() error {
	select {
	case <-time.After(b.delay):
		return nil
	case <-b.done:
		return context.Canceled
	}
}

// Read returns the next delayed chunk or the context error.
func (b *ctxBody) Read(p []byte) (int, error) {
	if len(b.chunks) == 0 {
		return 0, io.EOF
	}

	err := b.wait()
	if err != nil {
		return 0, err
	}

	n := copy(p, b.chunks[0])

	b.chunks = b.chunks[1:]

	return n, nil
}

// Close implements [io.Closer]; the simulated body has no resources to release.
func (*ctxBody) Close() error { return nil }

func TestGetObject_BodyStreamsPastRequestTimeout(t *testing.T) {
	t.Parallel()

	c := newGetClient(slowBodyResponse)
	out, err := c.GetObject(t.Context(), contracts.GetObjectInput{Key: testObjectKey})
	require.NoError(t, err)

	data, err := io.ReadAll(out.Body)
	require.NoError(t, err)
	assert.Equal(t, "hello world", string(data))
	require.NoError(t, out.Body.Close())
}

func TestGetObject_HeaderTimeout(t *testing.T) {
	t.Parallel()

	c := newGetClient(func(req *http.Request) (*http.Response, error) {
		<-req.Context().Done()

		return nil, req.Context().Err()
	})
	start := time.Now()
	out, err := c.GetObject(t.Context(), contracts.GetObjectInput{Key: testObjectKey})
	assert.Nil(t, out)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Less(t, time.Since(start), maxStreamWait)
}

func TestGetObject_CallerCancelAbortsBody(t *testing.T) {
	t.Parallel()

	c := newGetClient(slowBodyResponse)
	ctx, cancel := context.WithCancel(t.Context())
	out, err := c.GetObject(ctx, contracts.GetObjectInput{Key: testObjectKey})
	require.NoError(t, err)
	time.AfterFunc(shortRequestTimeout, cancel)

	_, err = io.ReadAll(out.Body)
	assert.ErrorIs(t, err, context.Canceled)
	require.NoError(t, out.Body.Close())
}

func TestGetObject_CloseReleasesRequestContext(t *testing.T) {
	t.Parallel()

	var reqCtx context.Context

	c := newGetClient(func(req *http.Request) (*http.Response, error) {
		reqCtx = req.Context()
		return newHTTPResponse(http.StatusOK, "data", nil), nil
	})
	out, err := c.GetObject(t.Context(), contracts.GetObjectInput{Key: testObjectKey})
	require.NoError(t, err)
	require.NoError(t, reqCtx.Err())
	require.NoError(t, out.Body.Close())
	assert.Error(t, reqCtx.Err())
}

// newGetClient constructs a streaming client with a short header timeout.
func newGetClient(fn func(*http.Request) (*http.Response, error)) *client.Client {
	return client.NewClient(client.ClientParams{
		Raw:            buildRawClientForTest(newMockHTTPClient(fn)),
		DefaultBucket:  "my-bucket",
		RequestTimeout: shortRequestTimeout,
	})
}

// slowBodyResponse returns two chunks delayed beyond the header timeout.
func slowBodyResponse(req *http.Request) (*http.Response, error) {
	resp := newHTTPResponse(http.StatusOK, "", map[string]string{"Content-Length": "11"})

	resp.Body = &ctxBody{done: req.Context().Done(), chunks: []string{"hello ", "world"}, delay: slowBodyDelay}
	return resp, nil
}
