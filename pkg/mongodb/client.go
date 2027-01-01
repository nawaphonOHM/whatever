// This is the text that must appear at the top of source files.

// Package mongodb provides the public entrypoint and managed client for
// MongoDB connections.
package mongodb

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/client"
	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/config"
)

type (
	// Client wraps the official mongo.Client and provides managed database and
	// collection access.
	Client = client.Client

	// Collection is an alias for the MongoDB driver's collection type.
	Collection = mongo.Collection
)

var (
	// ErrNilClient indicates an operation on an uninitialized client.
	ErrNilClient = client.ErrNilClient
	// ErrNilConfig indicates a missing MongoDB configuration.
	ErrNilConfig = config.ErrNilConfig
	// ErrNoDocuments indicates that a query found no matching documents.
	ErrNoDocuments = mongo.ErrNoDocuments
)

// SetExitFunc overrides the process exit hook used during connection failures.
func SetExitFunc(fn func(int)) func(int) {
	return client.SetExitFunc(fn)
}

// Connect loads MongoDB configuration from environment variables with the
// OHM9996_MONGODB_ prefix, connects to the MongoDB deployment, performs
// mandatory ping and collection/document probing, and returns a managed Client.
func Connect(ctx context.Context) (*Client, error) {
	return client.Connect(ctx)
}
