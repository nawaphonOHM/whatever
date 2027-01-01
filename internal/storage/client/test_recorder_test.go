// This is the text that must appear at the top of source files.

package client_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/url"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// recordedRequest captures the relevant request metadata and a bounded body prefix.
	recordedRequest struct {
		ReadErr       error
		Header        http.Header
		Query         url.Values
		Method        string
		Scheme        string
		Host          string
		Path          string
		Body          []byte
		ContentLength int64
		BodyLen       int64
	}

	// headWriter counts the complete body while retaining only its initial bytes.
	headWriter struct {
		buf bytes.Buffer
		n   int64
	}

	// recorder is a mock S3 transport that records every request and answers through respond.
	recorder struct {
		respond func(recordedRequest) *http.Response
		reqs    []recordedRequest
		mu      sync.Mutex
	}

	// trackedResponseBody records unread data when the SDK closes a mock response.
	trackedResponseBody struct {
		io.ReadCloser
		readErr   error
		closeErr  error
		remaining []byte
		closed    bool
	}
)

const (
	// recordedBodyLimit bounds the retained request body without limiting the byte count.
	recordedBodyLimit = 1 << 20
)

// Write counts p and retains the portion that fits in the body prefix.
func (w *headWriter) Write(p []byte) (int, error) {
	w.n += int64(len(p))

	room := recordedBodyLimit - w.buf.Len()
	if room <= 0 {
		return len(p), nil
	}

	_, err := w.buf.Write(p[:min(room, len(p))])

	return len(p), err
}

// newRecordedRequest copies request metadata and consumes the body for inspection.
func newRecordedRequest(req *http.Request) recordedRequest {
	rec := recordedRequest{
		Header: req.Header.Clone(), Query: req.URL.Query(), Method: req.Method,
		Scheme: req.URL.Scheme, Host: req.URL.Host, Path: req.URL.Path, ContentLength: req.ContentLength,
	}
	if req.Body != nil {
		w := &headWriter{}

		_, rec.ReadErr = io.Copy(w, req.Body)
		rec.Body, rec.BodyLen = w.buf.Bytes(), w.n
	}

	return rec
}

// roundTrip records a request before invoking the configured response callback.
func (r *recorder) roundTrip(req *http.Request) (*http.Response, error) {
	rec := newRecordedRequest(req)

	r.mu.Lock()

	r.reqs = append(r.reqs, rec)
	r.mu.Unlock()

	return r.respond(rec), nil
}

// all returns a snapshot of the recorded requests.
func (r *recorder) all() []recordedRequest {
	r.mu.Lock()
	defer r.mu.Unlock()

	return append([]recordedRequest(nil), r.reqs...)
}

// httpClient exposes the recorder through a mock HTTP transport.
func (r *recorder) httpClient() *http.Client {
	return newMockHTTPClient(r.roundTrip)
}

// sha256Hex formats the checksum used by request-body assertions.
func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// statusResponder produces an empty response with the requested status.
func statusResponder(status int) func(recordedRequest) *http.Response {
	return func(recordedRequest) *http.Response {
		return newHTTPResponse(status, "", nil)
	}
}

func (b *trackedResponseBody) Close() error {
	b.closed = true

	remaining, err := io.ReadAll(b.ReadCloser)

	b.remaining = append(b.remaining, remaining...)

	if b.readErr == nil {
		b.readErr = err
	}

	b.closeErr = b.ReadCloser.Close()

	return b.closeErr
}

// trackResponseBodies checks that the SDK consumes and closes mock responses.
func trackResponseBodies(
	t *testing.T, respond func(recordedRequest) *http.Response,
) func(recordedRequest) *http.Response {
	t.Helper()

	var bodies []*trackedResponseBody

	t.Cleanup(func() {
		require.NotEmpty(t, bodies)

		for _, body := range bodies {
			if !body.closed {
				assert.Fail(t, "response body was not closed")

				assert.NoError(t, body.Close())
			}

			assert.NoError(t, body.readErr)
			assert.NoError(t, body.closeErr)
			assert.Empty(t, body.remaining, "response body was not consumed")
		}
	})

	return func(req recordedRequest) *http.Response {
		resp := respond(req)
		body := &trackedResponseBody{ReadCloser: resp.Body}

		bodies = append(bodies, body)
		resp.Body = body

		return resp
	}
}
