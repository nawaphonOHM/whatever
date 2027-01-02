package client_test

import (
	"errors"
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

func xmlError(status int, code string) func(recordedRequest) *http.Response {
	return func(recordedRequest) *http.Response {
		body := "<Error><Code>" + code + "</Code><Message>m</Message></Error>"
		return newHTTPResponse(status, body, nil)
	}
}

func TestErrorMapping_ObjectVersusBucketVersusAccess(t *testing.T) {
	t.Parallel()

	tests := []struct {
		responseErr error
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
		{
			responseErr: dummySmithyError{code: storageErrNoSuchBucket},
			call:        callHead,
			want:        errBucket,
			name:        "head bucket missing",
		},
		{
			responseErr: dummySmithyError{code: storageErrAccessDenied},
			call:        callHead,
			want:        errDenied,
			name:        "head denied",
		},
		{
			responseErr: dummySmithyError{code: storageErrAccessDenied},
			call:        callExists,
			want:        errDenied,
			name:        "exists denied",
		},
		{
			responseErr: dummySmithyError{code: storageErrNoSuchBucket},
			call:        callExists,
			want:        errBucket,
			name:        "exists bucket",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			statusClient := newStatusClient(tc.responseErr)
			err := tc.call(t.Context(), statusClient)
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
	rec := &recorder{respond: func(request recordedRequest) *http.Response {
		statusCode := http.StatusNotFound
		if request.Method == http.MethodHead && request.Path == "/"+testBucket {
			statusCode = http.StatusOK
		}
		return newHTTPResponse(statusCode, "", nil)
	}}
	statusClient := connectRecordedHTTPServer(t, testConfigWithKeys(), rec)
	exists, err := statusClient.Exists(t.Context(), "", testObjectKey)
	require.NoError(t, err)
	assert.False(t, exists)
}
