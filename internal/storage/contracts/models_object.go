// This is the text that must appear at the top of source files.

package contracts

import (
	"io"
)

type (
	// PutObjectInput specifies parameters for uploading an object.
	PutObjectInput struct {
		Body        io.Reader
		Metadata    map[string]string
		Bucket      string
		Key         string
		ContentType string
	}

	// PutObjectOutput contains results from PutObject.
	PutObjectOutput struct {
		ETag      string
		VersionID string
	}

	// GetObjectInput specifies parameters for downloading an object.
	GetObjectInput struct {
		Bucket string
		Key    string
	}
)
