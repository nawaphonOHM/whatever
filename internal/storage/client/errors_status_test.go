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

func TestErrorMapping_ObjectVersusBucketVersusAccess(t *testing.T) {
	t.Parallel()

	tests := []struct {
		respond func(recordedRequest) *http.Response
		call    opCall
		want    error
		name    string
	}{
		{func(recordedRequest) *http.Response {
			return xmlErrorResponse(http.StatusNotFound, "NoSuchKey")
		}, callGet, errObject, "get no such key"},
		{func(recordedRequest) *http.Response {
			return xmlErrorResponse(http.StatusNotFound, "NoSuchBucket")
		}, callGet, errBucket, "get no such bucket"},
		{func(recordedRequest) *http.Response {
			return xmlErrorResponse(http.StatusForbidden, "AccessDenied")
		}, callGet, errDenied, "get access denied"},
		{func(recordedRequest) *http.Response {
			return xmlErrorResponse(http.StatusForbidden, "AccessDenied")
		}, callDelete, errDenied, "delete denied"},
		{func(recordedRequest) *http.Response {
			return xmlErrorResponse(http.StatusNotFound, "NoSuchBucket")
		}, callDelete, errBucket, "delete bucket"},
		{func(recordedRequest) *http.Response {
			return xmlErrorResponse(http.StatusNotFound, "NoSuchBucket")
		}, callList, errBucket, "list bucket"},
		{func(recordedRequest) *http.Response {
			return xmlErrorResponse(http.StatusForbidden, "AccessDenied")
		}, callList, errDenied, "list denied"},
		{func(rec recordedRequest) *http.Response {
			return headRouteResponse(&rec, http.StatusNotFound, http.StatusOK)
		}, callHead, errObject, "head object"},
		{func(rec recordedRequest) *http.Response {
			return headRouteResponse(&rec, http.StatusNotFound, http.StatusNotFound)
		}, callHead, errBucket, "head bucket"},
		{func(rec recordedRequest) *http.Response {
			return headRouteResponse(&rec, http.StatusNotFound, http.StatusForbidden)
		}, callHead, errObject, "head 404 then 403"},
		{func(rec recordedRequest) *http.Response {
			return headRouteResponse(&rec, http.StatusForbidden, http.StatusOK)
		}, callHead, errDenied, "head denied"},
		{func(rec recordedRequest) *http.Response {
			return headRouteResponse(&rec, http.StatusForbidden, http.StatusOK)
		}, callExists, errDenied, "exists denied"},
		{func(rec recordedRequest) *http.Response {
			return headRouteResponse(&rec, http.StatusNotFound, http.StatusNotFound)
		}, callExists, errBucket, "exists bucket"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.call(t.Context(), newStatusClient(t, tc.respond))
			require.ErrorIs(t, err, tc.want)
			assertNotOtherSentinels(t, err, tc.want)
		})
	}
}

func TestExists_FalseOnlyWhenObjectIsMissing(t *testing.T) {
	t.Parallel()

	c := newStatusClient(t, func(rec recordedRequest) *http.Response {
		return headRouteResponse(&rec, http.StatusNotFound, http.StatusOK)
	})
	exists, err := c.Exists(t.Context(), "", testObjectKey)
	require.NoError(t, err)
	assert.False(t, exists)
}

// newStatusClient builds a client that verifies SDK response-body consumption.
func newStatusClient(t *testing.T, responder func(recordedRequest) *http.Response) *client.Client {
	t.Helper()

	rec := &recorder{respond: responder}
	trackResponseBodies(t, rec)

	return client.NewClient(client.ClientParams{
		Raw:           buildRawClientForTest(rec.httpClient()),
		DefaultBucket: "my-bucket",
	})
}

// xmlErrorResponse builds an S3-style XML error response.
func xmlErrorResponse(status int, code string) *http.Response {
	return newHTTPResponse(status, "<Error><Code>"+code+"</Code><Message>m</Message></Error>", nil)
}

// headRouteResponse answers object and bucket HEAD requests with their respective statuses.
func headRouteResponse(rec *recordedRequest, objectStatus, bucketStatus int) *http.Response {
	if rec.Path == "/" {
		return newHTTPResponse(bucketStatus, "", nil)
	}

	return newHTTPResponse(objectStatus, "", nil)
}

func assertNotOtherSentinels(t *testing.T, err, want error) {
	t.Helper()

	for _, s := range []error{contracts.ErrObjectNotFound, contracts.ErrBucketNotFound, contracts.ErrAccessDenied} {
		if !errors.Is(s, want) {
			assert.NotErrorIs(t, err, s)
		}
	}
}
