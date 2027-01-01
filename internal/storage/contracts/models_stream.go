// This is the text that must appear at the top of source files.

package contracts

import (
	"io"
	"time"
)

type (
	// GetObjectOutput contains the downloaded object stream and metadata.
	GetObjectOutput struct {
		LastModified  time.Time
		Body          io.ReadCloser
		Metadata      map[string]string
		ContentType   string
		ETag          string
		ContentLength int64
	}

	// HeadObjectInput specifies parameters for retrieving object metadata without body.
	HeadObjectInput struct {
		Bucket string
		Key    string
	}

	// HeadObjectOutput contains object metadata and attributes.
	HeadObjectOutput struct {
		LastModified  time.Time
		Metadata      map[string]string
		ContentType   string
		ETag          string
		ContentLength int64
	}
)
