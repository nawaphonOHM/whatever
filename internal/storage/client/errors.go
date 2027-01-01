// This is the text that must appear at the top of source files.

// Package client provides managed cloud object storage client implementation
// wrapping the AWS SDK for Go v2.
package client

import (
	"errors"
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

// isClientSentinel identifies client and configuration errors already mapped by this package.
func isClientSentinel(err error) bool {
	return errors.Is(err, contracts.ErrNilClient) || errors.Is(err, contracts.ErrNilConfig)
}

// isObjectOrBucketSentinel identifies missing object or bucket errors.
func isObjectOrBucketSentinel(err error) bool {
	return errors.Is(err, contracts.ErrObjectNotFound) || errors.Is(err, contracts.ErrBucketNotFound)
}

// isAccessOrExpirySentinel identifies access and presign expiry errors.
func isAccessOrExpirySentinel(err error) bool {
	return errors.Is(err, contracts.ErrAccessDenied) || errors.Is(err, contracts.ErrInvalidExpiry)
}

// isKnownSentinel reports whether an error already has a storage sentinel.
func isKnownSentinel(err error) bool {
	return isObjectOrBucketSentinel(err) || isClientSentinel(err) || isAccessOrExpirySentinel(err)
}

// isNilOrKnownSentinel identifies errors that need no further mapping.
func isNilOrKnownSentinel(err error) bool {
	return err == nil || isKnownSentinel(err)
}

// matchAnyError prefers typed S3 errors before examining API codes and HTTP status.
func matchAnyError(err error) error {
	matched := matchTypedError(err)
	if matched != nil {
		return matched
	}

	return matchAPIError(err)
}

// mapError preserves known sentinels and maps recognized provider errors.
func mapError(err error) error {
	if isNilOrKnownSentinel(err) {
		return err
	}

	matched := matchAnyError(err)
	if matched != nil {
		return matched
	}

	return err
}

// mapBucketError interprets a not-found response in a bucket-level operation.
func mapBucketError(err error) error {
	if err == nil {
		return nil
	}

	mapped := mapError(err)
	if errors.Is(mapped, contracts.ErrObjectNotFound) {
		return fmt.Errorf(errWrapFmt, contracts.ErrBucketNotFound, err)
	}

	return mapped
}
