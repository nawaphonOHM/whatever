// This is the text that must appear at the top of source files.

// Package contracts defines abstract interfaces, data contracts, and errors
// for cloud object storage operations.
package contracts

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type (
	// Provider represents the cloud object storage provider type.
	Provider string

	// Storage defines the abstract contract interface for cloud object storage operations.
	Storage interface {
		// PutObject uploads an object from an io.Reader stream with optional metadata.
		// Any io.Reader is accepted: seekable bodies are sent as-is, other streams are buffered in
		// bounded parts (multipart upload for large or unknown-length streams).
		PutObject(ctx context.Context, input PutObjectInput) (*PutObjectOutput, error)
		// GetObject retrieves an object stream and its associated metadata.
		// The caller owns GetObjectOutput.Body and must Close it. The request timeout covers the time
		// until response headers arrive; reading the body is bounded only by the caller's context.
		GetObject(ctx context.Context, input GetObjectInput) (*GetObjectOutput, error)
		// DeleteObject deletes an object from the specified bucket.
		DeleteObject(ctx context.Context, input DeleteObjectInput) (*DeleteObjectOutput, error)
		// HeadObject retrieves object metadata without downloading the payload body.
		HeadObject(ctx context.Context, input HeadObjectInput) (*HeadObjectOutput, error)
		// ListObjects enumerates object summaries and common prefixes in a bucket.
		ListObjects(ctx context.Context, input ListObjectsInput) (*ListObjectsOutput, error)
		// Exists checks whether a specific object key exists in the bucket.
		// A missing object yields (false, nil); a missing bucket or access denial yields an error.
		Exists(ctx context.Context, bucket, key string) (bool, error)
		// PresignGetObject generates a pre-signed URL for downloading an object.
		// ExpiresIn of 0 uses the configured default; values above 7 days are rejected (ErrInvalidExpiry).
		PresignGetObject(ctx context.Context, input PresignGetObjectInput) (*PresignedURL, error)
		// PresignPutObject generates a pre-signed URL for uploading an object.
		PresignPutObject(ctx context.Context, input PresignPutObjectInput) (*PresignedURL, error)
		// Ping probes connectivity and accessibility of the object storage service.
		Ping(ctx context.Context) error
		// Provider returns the cloud provider type (AWS, GCS, or S3-compatible).
		Provider() Provider
		// DefaultBucket returns the default bucket configured for this storage client.
		DefaultBucket() string
		// RawClient returns the underlying AWS SDK v2 S3 client handle.
		RawClient() *s3.Client
	}
)

const (
	// ProviderAWS represents native Amazon Web Services S3.
	ProviderAWS Provider = "aws"
	// ProviderGCS represents Google Cloud Storage XML API (S3-compatible).
	ProviderGCS Provider = "gcs"
	// ProviderS3Compatible represents generic S3-compatible storage providers (e.g. MinIO, LocalStack).
	ProviderS3Compatible Provider = "s3-compatible"
)

// Sentinel errors for cloud object storage operations.
var (
	// ErrObjectNotFound is returned when the requested object key does not exist.
	ErrObjectNotFound = errors.New("storage object not found")
	// ErrBucketNotFound is returned when the target bucket does not exist.
	ErrBucketNotFound = errors.New("storage bucket not found")
	// ErrNilClient is returned when an operation is performed on an uninitialized client.
	ErrNilClient = errors.New("storage client is not initialized")
	// ErrNilConfig is returned when operations receive a nil configuration.
	ErrNilConfig = errors.New("storage config cannot be nil")
	// ErrAccessDenied is returned when the storage service rejects the request (HTTP 403).
	ErrAccessDenied = errors.New("storage access denied")
	// ErrInvalidExpiry is returned when a pre-signed URL expiration is negative or exceeds 7 days.
	ErrInvalidExpiry = errors.New("storage presign expiry is invalid")
)

// String returns the string representation of the Provider.
func (p Provider) String() string {
	return string(p)
}

// IsValid checks if the provider is one of the supported provider types.
func (p Provider) IsValid() bool {
	switch p {
	case ProviderAWS, ProviderGCS, ProviderS3Compatible:
		return true
	default:
		return false
	}
}
