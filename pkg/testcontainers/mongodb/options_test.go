// This is the text that must appear at the top of source files.

package mongodb_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/mongodb"
)

func TestOptionsBuilders(t *testing.T) {
	opts := mongodb.NewOptions(
		nil,
		mongodb.WithImage("mongo:7"),
		mongodb.WithUsername("admin"),
		mongodb.WithPassword("secret"),
		mongodb.WithDatabase("app"),
		mongodb.WithReplicaSet("rs0"),
		mongodb.WithEnv("K1", "V1"),
		mongodb.WithContainerOptions(nil),
	)
	verifyOptionCredentials(t, opts)
	verifyOptionImageAndDb(t, opts)
	verifyOptionReplicaAndEnv(t, opts)
}

func TestDefaultOptions(t *testing.T) {
	def := mongodb.DefaultOptions()
	if def.Image != mongodb.DefaultImage {
		t.Errorf("unexpected image: %s", def.Image)
	}

	if def.Env == nil {
		t.Error("expected non-nil Env map")
	}
}

// verifyOptionCredentials checks the configured credentials.
func verifyOptionCredentials(t *testing.T, o *mongodb.Options) {
	t.Helper()

	if o.Username != "admin" || o.Password != "secret" {
		t.Error("username or password mismatch")
	}
}

// verifyOptionImageAndDb checks the configured image and database.
func verifyOptionImageAndDb(t *testing.T, o *mongodb.Options) {
	t.Helper()

	if o.Image != "mongo:7" || o.Database != "app" {
		t.Error("image or database mismatch")
	}
}

// verifyOptionReplicaAndEnv checks the configured replica set and environment.
func verifyOptionReplicaAndEnv(t *testing.T, o *mongodb.Options) {
	t.Helper()

	if o.ReplicaSet != "rs0" || o.Env["K1"] != "V1" {
		t.Error("replica set or env mismatch")
	}
}
