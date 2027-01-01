// This is the text that must appear at the top of source files.

package config

import (
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// BaseFields defines core storage configuration including bucket, region, and credentials.
	BaseFields struct {
		Bucket          string `env:"OHM9996_STORAGE_BUCKET"`
		Region          string `env:"OHM9996_STORAGE_REGION" envDefault:"us-east-1"`
		AccessKeyID     string `env:"OHM9996_STORAGE_ACCESS_KEY_ID" envDefault:""`
		SecretAccessKey string `env:"OHM9996_STORAGE_SECRET_ACCESS_KEY" envDefault:""`
		SessionToken    string `env:"OHM9996_STORAGE_SESSION_TOKEN" envDefault:""`
	}

	// Config defines the complete configuration for object storage operations.
	Config struct {
		BaseFields
		EndpointFields
		TimeoutFields
	}
)

const (
	// MinPort is the lowest explicitly configured storage endpoint port.
	MinPort = 1
	// MaxPort is the highest explicitly configured storage endpoint port.
	MaxPort = 65535

	// MinBucketLength is the lower bound for AWS S3 and GCS bucket names.
	MinBucketLength = 3
	// MaxBucketLength is the upper bound for supported bucket names.
	MaxBucketLength = 222

	// maxPresignExpiryDays is the SigV4 limit in days.
	maxPresignExpiryDays = 7
	// hoursPerDay converts the SigV4 limit to hours.
	hoursPerDay = 24
	// MaxPresignExpiry is the maximum allowed duration for presigned URLs.
	MaxPresignExpiry = maxPresignExpiryDays * hoursPerDay * time.Hour
)

var (
	// ErrNilConfig is returned when validating a nil configuration.
	ErrNilConfig = contracts.ErrNilConfig
)
