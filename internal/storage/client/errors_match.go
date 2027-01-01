// This is the text that must appear at the top of source files.

// Package client provides managed cloud object storage client implementation
// wrapping the AWS SDK for Go v2.
package client

import (
	"errors"
	"fmt"
	"net/http"

	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

const (
	// errWrapFmt retains both the storage sentinel and the original provider error.
	errWrapFmt = "%w: %w"
)

// matchNotFoundType maps typed missing-object responses.
func matchNotFoundType(err error) error {
	if nsk, ok := errors.AsType[*types.NoSuchKey](err); ok {
		return fmt.Errorf(errWrapFmt, contracts.ErrObjectNotFound, nsk)
	}

	if nf, ok := errors.AsType[*types.NotFound](err); ok {
		return fmt.Errorf(errWrapFmt, contracts.ErrObjectNotFound, nf)
	}

	return nil
}

// matchNoSuchBucketType maps a typed missing-bucket response.
func matchNoSuchBucketType(err error) error {
	if nsb, ok := errors.AsType[*types.NoSuchBucket](err); ok {
		return fmt.Errorf(errWrapFmt, contracts.ErrBucketNotFound, nsb)
	}

	return nil
}

// matchTypedError recognizes the S3 error types that carry not-found semantics.
func matchTypedError(err error) error {
	mapped := matchNotFoundType(err)
	if mapped != nil {
		return mapped
	}

	return matchNoSuchBucketType(err)
}

// isNotFoundOr404 recognizes generic object-not-found API codes.
func isNotFoundOr404(code string) bool {
	return code == "NotFound" || code == "404"
}

// isObjectNotFoundCode recognizes missing-object API codes.
func isObjectNotFoundCode(code string) bool {
	return code == "NoSuchKey" || isNotFoundOr404(code)
}

// isAccessDeniedCode recognizes access-denied API codes.
func isAccessDeniedCode(code string) bool {
	return code == "AccessDenied" || code == "Forbidden" || code == "403"
}

// matchAPIErrorCode maps recognized provider codes while retaining the original error.
func matchAPIErrorCode(code string, err error) error {
	if isObjectNotFoundCode(code) {
		return fmt.Errorf(errWrapFmt, contracts.ErrObjectNotFound, err)
	}

	return matchBucketOrAccessCode(code, err)
}

// matchBucketOrAccessCode handles bucket-not-found and access-denied codes.
func matchBucketOrAccessCode(code string, err error) error {
	if code == "NoSuchBucket" {
		return fmt.Errorf(errWrapFmt, contracts.ErrBucketNotFound, err)
	}

	if isAccessDeniedCode(code) {
		return fmt.Errorf(errWrapFmt, contracts.ErrAccessDenied, err)
	}

	return nil
}

// mapHTTPStatus maps the HTTP statuses with known storage meanings.
func mapHTTPStatus(status int, err error) error {
	switch status {
	case http.StatusNotFound:
		return fmt.Errorf(errWrapFmt, contracts.ErrObjectNotFound, err)
	case http.StatusForbidden:
		return fmt.Errorf(errWrapFmt, contracts.ErrAccessDenied, err)
	}

	return nil
}

// matchHTTPStatus extracts and maps an AWS response status when present.
func matchHTTPStatus(err error) error {
	respErr, ok := errors.AsType[*awshttp.ResponseError](err)
	if !ok {
		return nil
	}

	return mapHTTPStatus(respErr.HTTPStatusCode(), err)
}

// matchSmithyAPIError maps a Smithy API error by its provider code.
func matchSmithyAPIError(err error) error {
	apiErr, ok := errors.AsType[smithy.APIError](err)
	if !ok {
		return nil
	}

	return matchAPIErrorCode(apiErr.ErrorCode(), err)
}

// matchAPIError prefers provider error codes over HTTP status fallback.
func matchAPIError(err error) error {
	mapped := matchSmithyAPIError(err)
	if mapped != nil {
		return mapped
	}

	return matchHTTPStatus(err)
}
