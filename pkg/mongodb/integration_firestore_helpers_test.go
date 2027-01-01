// This is the text that must appear at the top of source files.

package mongodb_test

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"go.mongodb.org/mongo-driver/v2/mongo"

	intclient "github.com/nawaphonOHM/whatever/v3/internal/mongodb/client"
)

const (
	// The default Firestore port is used when the URI omits a port.
	defaultFirestorePortNum = 443
)

// getLiveFirestoreURI returns the primary live-test URI or its alternate.
func getLiveFirestoreURI() string {
	if uri := os.Getenv(envFirestoreURI); uri != "" {
		return uri
	}

	return os.Getenv(envTestFirestoreURI)
}

// parsePort falls back to the Firestore TLS port for a missing or invalid port.
func parsePort(portStr string) int {
	if portStr == "" {
		return defaultFirestorePortNum
	}

	p, err := strconv.Atoi(portStr)
	if err != nil {
		return defaultFirestorePortNum
	}

	return p
}

// applyURIAuthEnv copies URI credentials into the test environment when present.
func applyURIAuthEnv(t *testing.T, user *url.Userinfo) {
	t.Helper()

	if user == nil {
		return
	}

	t.Setenv(envUsername, user.Username())

	if pass, ok := user.Password(); ok {
		t.Setenv(envPassword, pass)
	}
}

// applyParsedURIEnv copies connection settings from a parsed URI.
func applyParsedURIEnv(t *testing.T, uri *url.URL) {
	t.Helper()

	port := parsePort(uri.Port())
	t.Setenv(envHost, uri.Hostname())
	t.Setenv(envPort, strconv.Itoa(port))
	applyURIAuthEnv(t, uri.User)

	if db := strings.TrimPrefix(uri.Path, "/"); db != "" {
		t.Setenv("OHM9996_MONGODB_DATABASE", db)
	}
}

// setupLiveFirestoreEnv configures the environment from a live-test URI.
func setupLiveFirestoreEnv(t *testing.T, rawURI string) {
	t.Helper()

	u, err := url.Parse(rawURI)
	if err != nil {
		return
	}

	applyParsedURIEnv(t, u)
}

// setupFirestoreDemoEnv configures the mocked Firestore endpoint.
func setupFirestoreDemoEnv(t *testing.T) {
	t.Helper()
	t.Setenv(envHost, testFirestoreDemoHost)
	t.Setenv(envPort, "443")
	t.Setenv(envUsername, testUser)
	t.Setenv(envPassword, testPassword)
	t.Setenv("OHM9996_MONGODB_DATABASE", testFirestoreDemoDB)
}

// setupMockFirestorePingProbe replaces connectivity probes and returns their restore function.
func setupMockFirestorePingProbe(onPing func()) func() {
	restorePing := intclient.SetMockPingFirestore(func(context.Context, *mongo.Client, string) error {
		if onPing != nil {
			onPing()
		}

		return nil
	})
	restoreProbe := intclient.SetMockProbe(func(context.Context, *intclient.Client, string) error {
		return nil
	})

	return func() {
		// Restore both hooks so subsequent tests use their original probes.
		restorePing()
		restoreProbe()
	}
}

// setupResetFallbackMocks simulates a connection reset on the first ping.
func setupResetFallbackMocks(attempts *int) func() {
	restorePing := intclient.SetMockPing(func(context.Context, *mongo.Client) error {
		*attempts++
		if *attempts == 1 {
			return fmt.Errorf("incomplete read of full message: read tcp: %w", syscall.ECONNRESET)
		}

		return nil
	})
	restoreProbe := intclient.SetMockProbe(func(context.Context, *intclient.Client, string) error {
		return nil
	})

	return func() {
		restorePing()
		restoreProbe()
	}
}
