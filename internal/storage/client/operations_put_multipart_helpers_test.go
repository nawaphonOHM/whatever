package client_test

import (
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// zeroReader is a non-seekable stream of zero bytes.
	zeroReader struct{ left int64 }

	// errReader returns the configured error without producing data.
	errReader struct{ err error }
)

func TestPutObject_MultipartInitiateFailureNeedsNoAbort(t *testing.T) {
	t.Parallel()

	rec := &recorder{respond: func(rec recordedRequest) *http.Response {
		return failingControlResponse(&rec, isInitiate)
	}}
	_, err := putZeros(t, rec, partSize+1)
	require.ErrorIs(t, err, contracts.ErrAccessDenied)
	assert.Len(t, rec.all(), 1)
}

func TestPutObject_MultipartCompleteFailureAborts(t *testing.T) {
	t.Parallel()

	rec := &recorder{respond: func(rec recordedRequest) *http.Response {
		return failingControlResponse(&rec, isComplete)
	}}
	_, err := putZeros(t, rec, partSize+1)
	require.ErrorIs(t, err, contracts.ErrAccessDenied)

	reqs := rec.all()
	require.NotEmpty(t, reqs)
	assert.Equal(t, http.MethodDelete, reqs[len(reqs)-1].Method)
}

// Read fills the buffer with zeros until the configured length is exhausted.
func (z *zeroReader) Read(p []byte) (int, error) {
	if z.left <= 0 {
		return 0, io.EOF
	}

	n := int(min(int64(len(p)), z.left))
	clear(p[:n])

	z.left -= int64(n)

	return n, nil
}

// multipartResponse returns a multipart response, optionally failing one numbered part.
func multipartResponse(rec *recordedRequest, failPart string) *http.Response {
	if rec.Method == http.MethodPut {
		return partReply(*rec, failPart)
	}

	return controlReply(*rec)
}

// partReply responds to a part upload, failing the selected part if requested.
func partReply(rec recordedRequest, failPart string) *http.Response {
	if rec.Query.Get(partNumberParam) == failPart {
		return newHTTPResponse(http.StatusInternalServerError, "", nil)
	}

	return newHTTPResponse(http.StatusOK, "", map[string]string{"ETag": `"part-etag"`})
}

// controlReply responds to multipart initiation, completion, or abort.
func controlReply(rec recordedRequest) *http.Response {
	if rec.Method != http.MethodPost {
		return newHTTPResponse(http.StatusNoContent, "", nil)
	}

	if rec.Query.Has("uploads") {
		return newHTTPResponse(http.StatusOK, initiateXML, nil)
	}

	return newHTTPResponse(http.StatusOK, completeXMLBody, nil)
}

// Read returns the configured error.
func (e *errReader) Read([]byte) (int, error) { return 0, e.err }

// isInitiate identifies an initiation request.
func isInitiate(rec recordedRequest) bool {
	return rec.Method == http.MethodPost && rec.Query.Has("uploads")
}

// isComplete identifies a completion request.
func isComplete(rec recordedRequest) bool {
	return rec.Method == http.MethodPost && !rec.Query.Has("uploads")
}

// failingControlResponse rejects selected control requests and handles the others normally.
func failingControlResponse(rec *recordedRequest, shouldFail func(recordedRequest) bool) *http.Response {
	if shouldFail(*rec) {
		return xmlErrorResponse(http.StatusForbidden, "AccessDenied")
	}

	return multipartResponse(rec, "0")
}

// newMultipartRecorder creates a recorder that handles multipart requests.
func newMultipartRecorder(failPart string) *recorder {
	return &recorder{respond: func(rec recordedRequest) *http.Response {
		return multipartResponse(&rec, failPart)
	}}
}
