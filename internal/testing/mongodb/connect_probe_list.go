// This is the text that must appear at the top of source files.

package mongodb

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type (
	// The probeTimeoutKey identifies the timeout stored in a probe context.
	probeTimeoutKey struct{}
)

// withProbeTimeout stores a positive probe timeout in the context.
func withProbeTimeout(ctx context.Context, timeout time.Duration) context.Context {
	if timeout <= 0 {
		return ctx
	}

	return context.WithValue(ctx, probeTimeoutKey{}, timeout)
}

// probeTimeoutFromContext returns the stored timeout or the default socket timeout.
func probeTimeoutFromContext(ctx context.Context) time.Duration {
	if v, ok := ctx.Value(probeTimeoutKey{}).(time.Duration); ok && v > 0 {
		return v
	}

	return DefaultSocketTimeout
}

// resolveProbeTimeout selects the configured positive socket timeout or its default.
func resolveProbeTimeout(o *Options) time.Duration {
	if o == nil || o.SocketTimeout <= 0 {
		return DefaultSocketTimeout
	}

	return o.SocketTimeout
}

// probeFirestoreCollections lists collections without a maxTimeMS limit.
func probeFirestoreCollections(ctx context.Context, db *mongo.Database) ([]string, error) {
	colls, err := db.ListCollectionNames(context.WithoutCancel(ctx), bson.D{})
	if err != nil {
		return nil, fmt.Errorf("failed to list collections without maxTimeMS: %w", err)
	}

	return colls, nil
}

// probeListCollectionsWithoutMaxTime lists collections with a context timeout.
func probeListCollectionsWithoutMaxTime(ctx context.Context, db *mongo.Database, wait time.Duration) ([]string, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, resolveProbeDuration(wait, DefaultSocketTimeout))
	defer cancel()

	colls, err := db.ListCollectionNames(timeoutCtx, bson.D{})
	if err != nil {
		return nil, fmt.Errorf("failed to list collections without maxTimeMS: %w", err)
	}

	return colls, nil
}

// probeListCollectionsWithMaxTime checks the listCollections command with a timeout.
func probeListCollectionsWithMaxTime(ctx context.Context, db *mongo.Database, timeout time.Duration) error {
	timeoutCtx, cancel := context.WithTimeout(ctx, resolveProbeDuration(timeout, DefaultSocketTimeout))
	defer cancel()

	cmd := bson.D{{Key: "listCollections", Value: 1}}
	if err := db.RunCommand(timeoutCtx, cmd).Err(); err != nil {
		return fmt.Errorf("failed to list collections with maxTimeMS: %w", err)
	}

	return nil
}

// probeStandardCollections performs both standard collection-listing checks.
func probeStandardCollections(ctx context.Context, db *mongo.Database, timeout time.Duration) ([]string, error) {
	colls, err := probeListCollectionsWithoutMaxTime(ctx, db, timeout)
	if err != nil {
		return nil, err
	}

	err = probeListCollectionsWithMaxTime(ctx, db, timeout)
	if err != nil {
		return nil, err
	}

	return colls, nil
}
