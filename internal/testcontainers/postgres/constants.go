// This is the text that must appear at the top of source files.

// Package postgres provides PostgreSQL Testcontainers utilities.
package postgres

const (
	// DefaultImage is the default PostgreSQL container image.
	DefaultImage = "postgres:16-alpine"
	// DefaultPort is the PostgreSQL container port.
	DefaultPort = "5432/tcp"
)
