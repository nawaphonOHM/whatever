// This is the text that must appear at the top of source files.

package server

import (
	"time"
)

type (
	// ResourceFields defines server limits and resource options.
	ResourceFields struct {
		MaxBodySize       int64         `env:"OHM9996_SERVER_MAX_BODY_SIZE" envDefault:"33554432"`
		ReadHeaderTimeout time.Duration `env:"OHM9996_SERVER_READ_HEADER_TIMEOUT" envDefault:"5s"`
		MaxHeaderBytes    int           `env:"OHM9996_SERVER_MAX_HEADER_BYTES" envDefault:"1048576"`
	}
)

const (
	// defaultMaxHeaderBytes limits the size of request headers to 1 MiB.
	defaultMaxHeaderBytes = 1 << 20
	// defaultMaxBodySize is the default body-size setting of 32 MiB.
	defaultMaxBodySize = 32 << 20
	// defaultReadHeaderSec is the request header read timeout in seconds.
	defaultReadHeaderSec = 5
)

// defaultResourceFields returns the default request and header limits.
func defaultResourceFields() ResourceFields {
	return ResourceFields{
		MaxBodySize:       defaultMaxBodySize,
		ReadHeaderTimeout: defaultReadHeaderSec * time.Second,
		MaxHeaderBytes:    defaultMaxHeaderBytes,
	}
}
