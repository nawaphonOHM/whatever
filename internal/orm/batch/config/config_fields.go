package config

const DefaultReadBatchBytes int64 = 20 << 20

type Config struct {
	ReadBatchSize string `env:"OHM9996_ORM_READ_BATCH_SIZE" envDefault:"20MB"`
}
