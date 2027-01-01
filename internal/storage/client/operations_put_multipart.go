// This is the text that must appear at the top of source files.

package client

import (
	"bytes"
	"context"
	"errors"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// multipartUpload tracks a multipart request and its completed parts.
	multipartUpload struct {
		client   *Client
		bucket   *string
		key      *string
		uploadID *string
		parts    []types.CompletedPart
	}
)

const (
	// maxMultipartParts is the maximum part count accepted by S3.
	maxMultipartParts = 10000
)

var (
	// errTooManyParts indicates that the upload exceeds the supported part count.
	errTooManyParts = errors.New("storage upload exceeds the maximum number of multipart parts")
)

// checksumAlgorithm enables CRC32 for AWS while leaving compatible endpoints unchanged.
func (m *multipartUpload) checksumAlgorithm() types.ChecksumAlgorithm {
	if m.client.provider == contracts.ProviderAWS {
		return types.ChecksumAlgorithmCrc32
	}

	return ""
}

// create starts the upload and saves its identifier for subsequent requests.
func (m *multipartUpload) create(ctx context.Context, input contracts.PutObjectInput) error {
	params := &s3.CreateMultipartUploadInput{
		Bucket: m.bucket, Key: m.key, Metadata: input.Metadata, ChecksumAlgorithm: m.checksumAlgorithm(),
	}

	if input.ContentType != "" {
		params.ContentType = aws.String(input.ContentType)
	}

	out, err := m.client.rawClient.CreateMultipartUpload(ctx, params)
	if err != nil {
		return err
	}

	m.uploadID = out.UploadId

	return nil
}

// uploadPart sends one buffered part and records its completion metadata.
func (m *multipartUpload) uploadPart(ctx context.Context, data []byte) error {
	partCount := len(m.parts)
	if partCount >= maxMultipartParts {
		return errTooManyParts
	}

	number := aws.Int32(int32(partCount + 1))

	out, err := m.client.rawClient.UploadPart(ctx, &s3.UploadPartInput{
		Bucket: m.bucket, Key: m.key, UploadId: m.uploadID, PartNumber: number, Body: bytes.NewReader(data),
		ChecksumAlgorithm: m.checksumAlgorithm(),
	})
	if err != nil {
		return err
	}

	m.parts = append(m.parts, newCompletedPart(number, out))

	return nil
}

// uploadChunk reads and uploads the next part, reporting when the stream is exhausted.
func (m *multipartUpload) uploadChunk(ctx context.Context, rest io.Reader) (bool, error) {
	chunk, err := readChunk(rest, streamPartSize)
	if err != nil || len(chunk) == 0 {
		return true, err
	}

	return false, m.uploadPart(ctx, chunk)
}

// uploadRemaining uploads parts until the remaining stream is exhausted.
func (m *multipartUpload) uploadRemaining(ctx context.Context, rest io.Reader) error {
	done, err := m.uploadChunk(ctx, rest)
	if done || err != nil {
		return err
	}

	return m.uploadRemaining(ctx, rest)
}

// run uploads the first and remaining parts before completing the upload.
func (m *multipartUpload) run(ctx context.Context, first []byte, rest io.Reader) (*contracts.PutObjectOutput, error) {
	err := m.uploadPart(ctx, first)
	if err != nil {
		return nil, err
	}

	err = m.uploadRemaining(ctx, rest)
	if err != nil {
		return nil, err
	}

	return m.complete(ctx)
}
