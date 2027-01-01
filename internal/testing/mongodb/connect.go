// This is the text that must appear at the top of source files.

package mongodb

import (
	"context"
	"fmt"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Connect creates a TestClient using functional options with two-phase TLS fallback.
func Connect(ctx context.Context, opts ...Option) (*TestClient, error) {
	decorated := callstack.DecorateContextFunc(
		"testing.mongodb.Connect",
		func(ctx context.Context) (*TestClient, error) {
			o := NewOptions(opts...)
			return connectWithOptions(ctx, o)
		},
	)

	return decorated(ctx)
}

// ConnectURI connects to MongoDB using a connection URI string and functional options.
func ConnectURI(ctx context.Context, uri string, opts ...Option) (*TestClient, error) {
	decorated := callstack.DecorateContextFunc(
		"testing.mongodb.ConnectURI",
		func(ctx context.Context) (*TestClient, error) {
			if strings.TrimSpace(uri) == "" {
				return nil, ErrEmptyURI
			}

			allOpts := append([]Option{WithURI(uri)}, opts...)
			o := NewOptions(allOpts...)
			if o.Database == "" {
				o.Database = extractDatabaseFromURI(uri)
			}

			return connectWithOptions(ctx, o)
		},
	)

	return decorated(ctx)
}

// attemptConnection establishes a driver client and verifies mandatory ping and probe.
func attemptConnection(ctx context.Context, o *Options) (*TestClient, error) {
	clientOptions := BuildClientOptions(o)

	rawClient, err := mongo.Connect(clientOptions)
	if err != nil {
		return nil, fmt.Errorf(errCreateClientFormat, err)
	}

	err = verifyClientPingAndProbe(ctx, o, rawClient)
	if err != nil {
		return nil, err
	}

	return NewClient(rawClient, o.Database, o.IsFirestore()), nil
}

// fallbackTLSAttempt retries connection with TLS enabled if error indicates TLS requirement.
func fallbackTLSAttempt(ctx context.Context, o *Options, err error) (*TestClient, error) {
	if !o.EnableTLS && isTLSError(err) {
		tlsOptions := *o

		tlsOptions.EnableTLS = true

		return attemptConnection(ctx, &tlsOptions)
	}

	return nil, err
}

// connectWithOptions handles connection with two-phase TLS fallback.
func connectWithOptions(ctx context.Context, o *Options) (*TestClient, error) {
	if err := validateOptions(o); err != nil {
		return nil, err
	}

	client, err := attemptConnection(ctx, o)
	if err != nil {
		return fallbackTLSAttempt(ctx, o, err)
	}

	return client, nil
}
