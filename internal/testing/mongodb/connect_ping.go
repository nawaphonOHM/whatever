package mongodb

import (
	"context"
	"errors"
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/client"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

const (
	// The errPingFormat wraps a failed connectivity check.
	errPingFormat = "failed to ping mongodb: %w"
	// The errProbeFormat wraps a failed collection probe.
	errProbeFormat = "failed to probe mongodb: %w"
	// The errCreateClientFormat wraps a failed driver client creation.
	errCreateClientFormat = "failed to create mongodb client: %w"
)

var (
	// The pingClient is the replaceable MongoDB connectivity check.
	pingClient = defaultPingClient
	// The pingFirestoreClient is the replaceable Firestore connectivity check.
	pingFirestoreClient = defaultPingFirestoreClient
	// The probeClient is the replaceable collection and document probe.
	probeClient = defaultProbeClient
)

// defaultPingClient checks connectivity using the primary read preference.
func defaultPingClient(ctx context.Context, rawClient *mongo.Client) error {
	return rawClient.Ping(ctx, readpref.Primary())
}

// defaultPingFirestoreClient checks connectivity by reading a Firestore collection.
func defaultPingFirestoreClient(ctx context.Context, rawClient *mongo.Client, dbName string) error {
	db := rawClient.Database(resolveDBName(dbName))
	res := db.Collection("ping").FindOne(ctx, bson.D{})

	err := res.Err()
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return err
	}

	return nil
}

// pingFirestore delegates to the current Firestore connectivity check.
func pingFirestore(ctx context.Context, rawClient *mongo.Client, dbName string) error {
	return pingFirestoreClient(ctx, rawClient, dbName)
}

// resolveDatabaseName extracts the target database name from options.
func resolveDatabaseName(o *Options) string {
	if o == nil {
		return ""
	}

	return o.Database
}

// dispatchPing selects the connectivity check for the configured backend.
func dispatchPing(ctx context.Context, o *Options, rawClient *mongo.Client) error {
	if o != nil && o.IsFirestore() {
		return pingFirestore(ctx, rawClient, resolveDatabaseName(o))
	}

	return pingClient(ctx, rawClient)
}

// verifyClientPing disconnects the client if its connectivity check fails.
func verifyClientPing(ctx context.Context, o *Options, rawClient *mongo.Client) error {
	err := dispatchPing(ctx, o, rawClient)
	if err != nil {
		disconnectErr := rawClient.Disconnect(ctx)
		if disconnectErr != nil {
			return errors.Join(fmt.Errorf(errPingFormat, err), disconnectErr)
		}

		return fmt.Errorf(errPingFormat, err)
	}

	return nil
}

// verifyClientProbe disconnects the client if the collection probe fails.
func verifyClientProbe(ctx context.Context, rawClient *mongo.Client, database string, isFirestore ...bool) error {
	managedClient := client.NewClient(rawClient, database, isFirestore...)

	err := probeClient(ctx, managedClient, database)
	if err != nil {
		disconnectErr := rawClient.Disconnect(ctx)
		if disconnectErr != nil {
			return errors.Join(fmt.Errorf(errProbeFormat, err), disconnectErr)
		}

		return fmt.Errorf(errProbeFormat, err)
	}

	return nil
}

// verifyClientPingAndProbe verifies mandatory ping and collection/document probe,
// disconnecting the client if either fails.
func verifyClientPingAndProbe(ctx context.Context, o *Options, rawClient *mongo.Client) error {
	err := verifyClientPing(ctx, o, rawClient)
	if err != nil {
		return err
	}

	probeCtx := withProbeTimeout(ctx, resolveProbeTimeout(o))

	return verifyClientProbe(probeCtx, rawClient, resolveDatabaseName(o), o.IsFirestore())
}
