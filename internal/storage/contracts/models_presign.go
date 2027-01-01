// This is the text that must appear at the top of source files.

package contracts

import (
	"time"
)

type (
	// PresignGetObjectInput specifies parameters for generating pre-signed GET URL.
	PresignGetObjectInput struct {
		Bucket    string
		Key       string
		ExpiresIn time.Duration
	}

	// PresignPutObjectInput specifies parameters for generating pre-signed PUT URL.
	PresignPutObjectInput struct {
		Bucket      string
		Key         string
		ContentType string
		ExpiresIn   time.Duration
	}

	// PresignedURL contains the pre-signed URL and request metadata.
	PresignedURL struct {
		Headers   map[string][]string
		URL       string
		Method    string
		ExpiresIn time.Duration
	}
)
