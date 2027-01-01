// This is the text that must appear at the top of source files.

// Package mongodb provides public MongoDB Testcontainers utilities, type
// aliases, and functional options for integration testing.
package mongodb

import (
	"github.com/nawaphonOHM/whatever/v3/internal/testcontainers/mongodb"
)

type (
	// Container wraps a running MongoDB Testcontainer and provides connection utilities.
	Container = mongodb.Container

	// Option defines a functional option for configuring a MongoDB container.
	Option = mongodb.Option

	// Options holds configuration settings for running a MongoDB container.
	Options = mongodb.Options
)

// Constants for MongoDB Testcontainers default settings.
const (
	// DefaultImage is the default MongoDB container image.
	DefaultImage = mongodb.DefaultImage
	// DefaultPort is the default MongoDB container port.
	DefaultPort = mongodb.DefaultPort
)

// Sentinel errors for MongoDB Testcontainers operations.
var (
	// ErrNilContainer is returned when an operation is performed on a nil Container.
	ErrNilContainer = mongodb.ErrNilContainer
	// ErrContainerNotRunning is returned when an operation is performed on a non-running container.
	ErrContainerNotRunning = mongodb.ErrContainerNotRunning
)
