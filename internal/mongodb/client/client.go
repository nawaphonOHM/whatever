// This is the text that must appear at the top of source files.

// Package client provides the managed MongoDB client wrapper, connection
// lifecycle management, and official mongo-driver options construction.
package client

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type (
	// Client wraps the official mongo.Client and manages connection pooling,
	// lifecycle operations, and default database resolution.
	Client struct {
		rawClient       *mongo.Client
		defaultDatabase string
		isFirestore     bool
	}
)

var (
	// ErrNilClient indicates that the MongoDB client is not initialized.
	ErrNilClient = errors.New("mongodb client is not initialized")
)

// NewClient creates a new Client wrapping an existing mongo.Client with a
// default database and optional Firestore mode.
func NewClient(rawClient *mongo.Client, defaultDatabase string, isFirestore ...bool) *Client {
	var firestore bool

	if len(isFirestore) > 0 {
		firestore = isFirestore[0]
	}

	return &Client{
		rawClient:       rawClient,
		defaultDatabase: defaultDatabase,
		isFirestore:     firestore,
	}
}

// IsFirestore reports whether the client is configured to connect to Google Cloud Firestore.
func (client *Client) IsFirestore() bool {
	if client == nil {
		return false
	}

	return client.isFirestore
}

func (client *Client) isNil() bool {
	return client == nil || client.rawClient == nil
}

// Ping sends a ping command to verify connectivity to the MongoDB deployment,
// or performs a Firestore dummy read query if connected to Google Cloud Firestore.
func (client *Client) Ping(ctx context.Context) error {
	if client.isNil() {
		return ErrNilClient
	}

	if client.isFirestore {
		return pingFirestore(ctx, client.rawClient, client.defaultDatabase)
	}

	return client.rawClient.Ping(ctx, readpref.Primary())
}

// Disconnect gracefully closes all sockets in the client connection pool.
func (client *Client) Disconnect(ctx context.Context) error {
	if client.isNil() {
		return ErrNilClient
	}

	return client.rawClient.Disconnect(ctx)
}

// RawClient returns the underlying official *mongo.Client handle.
func (client *Client) RawClient() *mongo.Client {
	if client == nil {
		return nil
	}

	return client.rawClient
}

// resolveDBName returns the target database name or default fallback.
func (client *Client) resolveDBName(name ...string) string {
	if len(name) > 0 && name[0] != "" {
		return name[0]
	}

	return client.defaultDatabase
}

// Database returns a handle to the specified database.
// If no database name or an empty name is provided, it falls back to the
// configured default database. Returns nil if the client is not initialized.
func (client *Client) Database(name ...string) *mongo.Database {
	if client.isNil() {
		return nil
	}

	return client.rawClient.Database(client.resolveDBName(name...))
}

// Collection returns a handle for a collection in the specified database.
// If dbName is omitted or empty, it falls back to default database.
func (client *Client) Collection(name string, dbName ...string) *mongo.Collection {
	db := client.Database(dbName...)
	if db == nil {
		return nil
	}

	return db.Collection(name)
}
