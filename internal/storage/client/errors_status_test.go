package client_test

import (
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

var (
	errObject = contracts.ErrObjectNotFound
	errBucket = contracts.ErrBucketNotFound
	errDenied = contracts.ErrAccessDenied
)

const (
	storageErrNoSuchKey    = "NoSuchKey"
	storageErrNoSuchBucket = "NoSuchBucket"
	storageErrAccessDenied = "AccessDenied"
)

func newStatusClient(responseErr error) *client.Client {
	httpClient := newMockHTTPClient(func(*http.Request) (*http.Response, error) {
		return nil, responseErr
	})
	return client.NewClient(client.ClientParams{
		Raw:           buildRawClientForTest(httpClient),
		DefaultBucket: "my-bucket",
	})
}

func newHeadStatusClient(
	responder func(recordedRequest) *http.Response,
	responses *[]*http.Response,
) *client.Client {
	rec := &recorder{respond: func(request recordedRequest) *http.Response {
		response := responder(request)
		*responses = append(*responses, response)
		return response
	}}
	return client.NewClient(client.ClientParams{
		Raw:           buildRawClientForTest(rec.httpClient()),
		DefaultBucket: "my-bucket",
	})
}

func xmlError(status int, code string) func(recordedRequest) *http.Response {
	return func(recordedRequest) *http.Response {
		body := "<Error><Code>" + code + "</Code><Message>m</Message></Error>"
		return newHTTPResponse(status, body, nil)
	}
}

// headRoute returns object and bucket HEAD responses based on the request path.
func headRoute(objectStatus, bucketStatus int) func(recordedRequest) *http.Response {
	return func(request recordedRequest) *http.Response {
		if request.Path == "/" {
			return newHTTPResponse(bucketStatus, "", nil)
		}
		return newHTTPResponse(objectStatus, "", nil)
	}
}

func TestErrorMapping_ObjectVersusBucketVersusAccess(t *testing.T) {
	t.Parallel()

	tests := []struct {
		responseErr error
		respond     func(recordedRequest) *http.Response
		call        opCall
		want        error
		name        string
	}{
		{
			responseErr: dummySmithyError{code: storageErrNoSuchKey},
			call:        callGet,
			want:        errObject,
			name:        "get no such key",
		},
		{
			responseErr: dummySmithyError{code: storageErrNoSuchBucket},
			call:        callGet,
			want:        errBucket,
			name:        "get no such bucket",
		},
		{
			responseErr: dummySmithyError{code: storageErrAccessDenied},
			call:        callGet,
			want:        errDenied,
			name:        "get access denied",
		},
		{
			responseErr: dummySmithyError{code: storageErrAccessDenied},
			call:        callDelete,
			want:        errDenied,
			name:        "delete denied",
		},
		{
			responseErr: dummySmithyError{code: storageErrNoSuchBucket},
			call:        callDelete,
			want:        errBucket,
			name:        "delete bucket",
		},
		{
			responseErr: dummySmithyError{code: storageErrNoSuchBucket},
			call:        callList,
			want:        errBucket,
			name:        "list bucket",
		},
		{
			responseErr: dummySmithyError{code: storageErrAccessDenied},
			call:        callList,
			want:        errDenied,
			name:        "list denied",
		},
		{respond: headRoute(http.StatusNotFound, http.StatusOK), call: callHead, want: errObject, name: "head object"},
		{respond: headRoute(http.StatusNotFound, http.StatusNotFound), call: callHead, want: errBucket, name: "head bucket"},
		{respond: headRoute(http.StatusNotFound, http.StatusForbidden), call: callHead, want: errObject, name: "head 404 then 403"},
		{respond: headRoute(http.StatusForbidden, http.StatusOK), call: callHead, want: errDenied, name: "head denied"},
		{respond: headRoute(http.StatusForbidden, http.StatusOK), call: callExists, want: errDenied, name: "exists denied"},
		{respond: headRoute(http.StatusNotFound, http.StatusNotFound), call: callExists, want: errBucket, name: "exists bucket"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var responses []*http.Response
			var statusClient *client.Client
			if tc.respond != nil {
				statusClient = newHeadStatusClient(tc.respond, &responses)
			} else {
				statusClient = newStatusClient(tc.responseErr)
			}
			err := tc.call(t.Context(), statusClient)
			for _, response := range responses {
				_, readErr := io.Copy(io.Discard, response.Body)
				closeErr := response.Body.Close()
				require.NoError(t, errors.Join(readErr, closeErr))
			}
			require.ErrorIs(t, err, tc.want)
			assertNotOtherSentinels(t, err, tc.want)
		})
	}
}

func assertNotOtherSentinels(t *testing.T, err, want error) {
	t.Helper()
	for _, s := range []error{contracts.ErrObjectNotFound, contracts.ErrBucketNotFound, contracts.ErrAccessDenied} {
		if !errors.Is(s, want) {
			assert.NotErrorIs(t, err, s)
		}
	}
}

func TestExists_FalseOnlyWhenObjectIsMissing(t *testing.T) {
	t.Parallel()
	var responses []*http.Response
	statusClient := newHeadStatusClient(headRoute(http.StatusNotFound, http.StatusOK), &responses)
	exists, err := statusClient.Exists(t.Context(), "", testObjectKey)
	for _, response := range responses {
		_, readErr := io.Copy(io.Discard, response.Body)
		closeErr := response.Body.Close()
		require.NoError(t, errors.Join(readErr, closeErr))
	}
	require.NoError(t, err)
	assert.False(t, exists)
}
