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
		call    opCall
		want    error
		name    string
	}{
		{dummySmithyError{code: "NoSuchKey"}, callGet, errObject, "get no such key"},
		{dummySmithyError{code: "NoSuchBucket"}, callGet, errBucket, "get no such bucket"},
		{dummySmithyError{code: "AccessDenied"}, callGet, errDenied, "get access denied"},
		{dummySmithyError{code: "AccessDenied"}, callDelete, errDenied, "delete denied"},
		{dummySmithyError{code: "NoSuchBucket"}, callDelete, errBucket, "delete bucket"},
		{dummySmithyError{code: "NoSuchBucket"}, callList, errBucket, "list bucket"},
		{dummySmithyError{code: "AccessDenied"}, callList, errDenied, "list denied"},
		{dummySmithyError{code: "NotFound"}, callHead, errObject, "head object"},
		{dummySmithyError{code: "NoSuchBucket"}, callHead, errBucket, "head bucket"},
		{dummySmithyError{code: "NotFound"}, callHead, errObject, "head not found"},
		{dummySmithyError{code: "AccessDenied"}, callHead, errDenied, "head denied"},
		{dummySmithyError{code: "AccessDenied"}, callExists, errDenied, "exists denied"},
		{dummySmithyError{code: "NoSuchBucket"}, callExists, errBucket, "exists bucket"},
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

	statusClient := newStatusClient(dummySmithyError{code: "NoSuchKey"})
	exists, err := statusClient.Exists(t.Context(), "", testObjectKey)
	require.NoError(t, err)
	assert.False(t, exists)
}
