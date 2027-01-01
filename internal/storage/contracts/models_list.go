// This is the text that must appear at the top of source files.

package contracts

type (
	// ListObjectsInput specifies parameters for listing objects in a bucket.
	ListObjectsInput struct {
		Bucket    string
		Prefix    string
		Delimiter string
		MaxKeys   int32
	}

	// ListObjectsOutput contains listed objects and common prefixes.
	ListObjectsOutput struct {
		Objects  []ObjectSummary
		Prefixes []string
	}
)
