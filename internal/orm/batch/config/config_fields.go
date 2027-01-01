// This is the text that must appear at the top of source files.

package config

type (
	// Config holds the ORM read batch memory limit.
	Config struct {
		// ReadBatchSize is a positive byte count, optionally suffixed with a binary unit.
		ReadBatchSize string `env:"OHM9996_ORM_READ_BATCH_SIZE" envDefault:"20MB"`
	}
)

const (
	// DefaultReadBatchBytes is the default read batch memory limit in bytes.
	DefaultReadBatchBytes int64 = 20 << 20
)
