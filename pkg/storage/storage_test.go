// This is the text that must appear at the top of source files.

package storage_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

const (
	// testBucket identifies the fixture bucket used across public API tests.
	testBucket = "test-bucket"
	// testKey identifies the fixture object used across public API tests.
	testKey = "test-key"
	// testETag is an example of a quoted S3 entity tag.
	testETag = "\"etag-123\""
	// testSize exercises the object summary size field.
	testSize = 42
	// testLength exercises the downloaded object length field.
	testLength = 100
	// testURLString exercises the presigned URL field.
	testURLString = "https://example.com"
	// testExpiry exercises the presigned request expiry field.
	testExpiry = 30 * time.Minute
)

func TestPublicTypeAliasesAndConstants(t *testing.T) {
	t.Parallel()

	assert.Equal(t, contracts.ProviderAWS, storage.ProviderAWS)
	assert.Equal(t, contracts.ProviderGCS, storage.ProviderGCS)
	assert.Equal(t, contracts.ProviderS3Compatible, storage.ProviderS3Compatible)

	assert.ErrorIs(t, storage.ErrObjectNotFound, contracts.ErrObjectNotFound)
	assert.ErrorIs(t, storage.ErrBucketNotFound, contracts.ErrBucketNotFound)
	assert.ErrorIs(t, storage.ErrNilClient, contracts.ErrNilClient)
	assert.ErrorIs(t, storage.ErrNilConfig, contracts.ErrNilConfig)
}

func TestPublicModels_PutAndGet(t *testing.T) {
	t.Parallel()

	putIn := storage.PutObjectInput{Bucket: testBucket, Key: testKey}
	assert.Equal(t, testBucket, putIn.Bucket)
	assert.Equal(t, testKey, putIn.Key)

	putOut := storage.PutObjectOutput{ETag: testETag}
	assert.Equal(t, testETag, putOut.ETag)

	now := time.Now().UTC()
	getOut := storage.GetObjectOutput{ContentLength: testLength, LastModified: now}
	assert.Equal(t, int64(testLength), getOut.ContentLength)
	assert.Equal(t, now, getOut.LastModified)
}

func TestPublicModels_Manage(t *testing.T) {
	t.Parallel()

	delIn := storage.DeleteObjectInput{Bucket: testBucket}
	assert.Equal(t, testBucket, delIn.Bucket)

	delOut := storage.DeleteObjectOutput{VersionID: "v1"}
	assert.Equal(t, "v1", delOut.VersionID)

	headOut := storage.HeadObjectOutput{ETag: testETag}
	assert.Equal(t, testETag, headOut.ETag)

	summary := storage.ObjectSummary{Size: testSize}
	assert.Equal(t, int64(testSize), summary.Size)
}

func TestPublicModels_Presign(t *testing.T) {
	t.Parallel()

	presignGet := storage.PresignGetObjectInput{ExpiresIn: time.Hour}
	assert.Equal(t, time.Hour, presignGet.ExpiresIn)

	presignPut := storage.PresignPutObjectInput{ExpiresIn: testExpiry}
	assert.Equal(t, testExpiry, presignPut.ExpiresIn)

	presigned := storage.PresignedURL{URL: testURLString}
	assert.Equal(t, testURLString, presigned.URL)
}

func TestPublicSentinelErrors_AccessAndExpiry(t *testing.T) {
	t.Parallel()

	assert.ErrorIs(t, storage.ErrAccessDenied, contracts.ErrAccessDenied)
	assert.ErrorIs(t, storage.ErrInvalidExpiry, contracts.ErrInvalidExpiry)
}
