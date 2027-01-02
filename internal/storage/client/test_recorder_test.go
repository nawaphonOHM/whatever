package client_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sync"
)

const recordedBodyLimit = 1 << 20

type recordedRequest struct {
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

type headWriter struct {
	buf bytes.Buffer
	n   int64
}

func (w *headWriter) Write(p []byte) (int, error) {
	w.n += int64(len(p))
	room := recordedBodyLimit - w.buf.Len()
	if room <= 0 {
		return len(p), nil
	}
	_, err := w.buf.Write(p[:min(room, len(p))])
	return len(p), err
}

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

// recorder is a mock S3 transport that records every request and answers through respond.
type recorder struct {
	respond    func(recordedRequest) *http.Response
	respondErr func(recordedRequest) error
	reqs       []recordedRequest
	responses  []*http.Response
	mu         sync.Mutex
}

func (r *recorder) roundTrip(req *http.Request) (*http.Response, error) {
	rec := newRecordedRequest(req)
	r.mu.Lock()
	r.reqs = append(r.reqs, rec)
	r.mu.Unlock()
	if r.respondErr != nil {
		return nil, r.respondErr(rec)
	}
	response := r.respond(rec)
	r.mu.Lock()
	r.responses = append(r.responses, response)
	r.mu.Unlock()
	return response, nil
}

func (r *recorder) all() []recordedRequest {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]recordedRequest(nil), r.reqs...)
}

func (r *recorder) closeResponseBodies() error {
	r.mu.Lock()
	responses := append([]*http.Response(nil), r.responses...)
	r.mu.Unlock()
	var closeErrors []error
	for _, response := range responses {
		if response == nil || response.Body == nil {
			continue
		}
		if _, err := io.Copy(io.Discard, response.Body); err != nil {
			closeErrors = append(closeErrors, err)
		}
		if err := response.Body.Close(); err != nil {
			closeErrors = append(closeErrors, err)
		}
	}
	return errors.Join(closeErrors...)
}

func (r *recorder) httpClient() *http.Client {
	return newMockHTTPClient(r.roundTrip)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func statusResponder(status int) func(recordedRequest) *http.Response {
	return func(recordedRequest) *http.Response {
		return newHTTPResponse(status, "", nil)
	}
}
