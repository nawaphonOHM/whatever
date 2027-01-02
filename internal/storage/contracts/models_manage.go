package contracts

import (
	"time"
)

type (
	// DeleteObjectInput specifies parameters for deleting an object.
	DeleteObjectInput struct {
		Bucket string
		Key    string
	}

	// DeleteObjectOutput contains results from DeleteObject.
	DeleteObjectOutput struct {
		VersionID string
	}

	// ObjectSummary provides metadata overview for a listed object.
	ObjectSummary struct {
		LastModified time.Time
		Key          string
		ETag         string
		Size         int64
	}
)
