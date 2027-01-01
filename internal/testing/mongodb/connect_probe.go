// This is the text that must appear at the top of source files.

package mongodb

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/client"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// resolveDBName uses the admin database when no database is specified.
func resolveDBName(dbName string) string {
	if dbName == "" {
		return "admin"
	}

	return dbName
}

// chooseTargetColl selects a collection to probe, falling back to probe when empty.
func chooseTargetColl(colls []string) string {
	if len(colls) > 0 {
		return colls[rand.IntN(len(colls))]
	}

	return "probe"
}

// resolveProbeDuration substitutes the default for a nonpositive duration.
func resolveProbeDuration(d, defaultDur time.Duration) time.Duration {
	if d <= 0 {
		return defaultDur
	}

	return d
}

// probeDocument reads one document and accepts an empty collection.
func probeDocument(ctx context.Context, db *mongo.Database, coll string) error {
	res := db.Collection(coll).FindOne(ctx, bson.D{})
	if err := res.Err(); err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return fmt.Errorf("failed to probe document in collection %q: %w", coll, err)
	}

	return nil
}

// probeCollections lists collections using the backend-specific strategy.
func probeCollections(ctx context.Context, c *client.Client, db *mongo.Database, wait time.Duration) ([]string, error) {
	if c.IsFirestore() {
		return probeFirestoreCollections(ctx, db)
	}

	return probeStandardCollections(ctx, db, wait)
}

// resolveProbeDatabase obtains the database handle for a probe.
func resolveProbeDatabase(c *client.Client, dbName string) (*mongo.Database, error) {
	if c == nil {
		return nil, ErrNilClient
	}

	db := c.Database(resolveDBName(dbName))
	if db == nil {
		return nil, ErrNilClient
	}

	return db, nil
}

// defaultProbeClient checks collection listing and document access.
func defaultProbeClient(ctx context.Context, c *client.Client, dbName string) error {
	db, err := resolveProbeDatabase(c, dbName)
	if err != nil {
		return err
	}

	colls, err := probeCollections(ctx, c, db, probeTimeoutFromContext(ctx))
	if err != nil {
		return err
	}

	return probeDocument(ctx, db, chooseTargetColl(colls))
}
