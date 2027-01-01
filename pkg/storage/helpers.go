// This is the text that must appear at the top of source files.

package storage

import (
	"bytes"
	"io"
)

// ReadAllBody reads all data from GetObjectOutput.Body and closes it safely.
// If output is nil or output.Body is nil, it returns nil bytes and nil error.
func ReadAllBody(output *GetObjectOutput) ([]byte, error) {
	if output == nil {
		return nil, nil
	}

	return readAndClose(output.Body)
}

// NewPutObjectBytes creates a PutObjectInput from a byte slice with given key, content type, and bucket.
func NewPutObjectBytes(bucket, key string, data []byte, contentType string) PutObjectInput {
	return PutObjectInput{
		Bucket:      bucket,
		Key:         key,
		Body:        bytes.NewReader(data),
		ContentType: contentType,
	}
}

// readAndClose reads a response body and returns the read error before any close error.
func readAndClose(body io.ReadCloser) ([]byte, error) {
	if body == nil {
		return nil, nil
	}

	data, err := io.ReadAll(body)
	closeErr := body.Close()

	if err != nil {
		return data, err
	}

	return data, closeErr
}
