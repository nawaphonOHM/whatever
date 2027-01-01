// This is the text that must appear at the top of source files.

package config

import (
	"time"
)

type (
	// Config contains PostgreSQL connection and pool settings.
	Config struct {
		Host            string        `env:"OHM9996_POSTGRES_HOST"`
		Database        string        `env:"OHM9996_POSTGRES_DATABASE" envDefault:""`
		Username        string        `env:"OHM9996_POSTGRES_USERNAME" envDefault:""`
		Password        string        `env:"OHM9996_POSTGRES_PASSWORD" envDefault:""`
		SSLMode         string        `env:"OHM9996_POSTGRES_SSL_MODE" envDefault:"prefer"`
		AppName         string        `env:"OHM9996_POSTGRES_APP_NAME" envDefault:""`
		ConnectTimeout  time.Duration `env:"OHM9996_POSTGRES_CONNECT_TIMEOUT" envDefault:"10s"`
		MaxConnIdleTime time.Duration `env:"OHM9996_POSTGRES_MAX_CONN_IDLE_TIME" envDefault:"10m"`
		Port            int           `env:"OHM9996_POSTGRES_PORT" envDefault:"5432"`
		MaxConns        int32         `env:"OHM9996_POSTGRES_MAX_CONNS" envDefault:"10"`
		MinConns        int32         `env:"OHM9996_POSTGRES_MIN_CONNS" envDefault:"0"`
	}
)
