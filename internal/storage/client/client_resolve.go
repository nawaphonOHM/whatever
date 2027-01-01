// This is the text that must appear at the top of source files.

// Package client provides managed cloud object storage client implementation
// wrapping the AWS SDK for Go v2.
package client

import (
	"context"
	"fmt"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

const (
	// errExpiryFmt includes the rejected duration and the permitted maximum.
	errExpiryFmt = "%w: %v (allowed: >0 and <= %v)"
)

// isNil reports whether the client cannot make storage requests.
func (c *Client) isNil() bool {
	return c == nil || c.rawClient == nil
}

// isPresignNil reports whether either client required for presigning is missing.
func (c *Client) isPresignNil() bool {
	return c == nil || c.rawClient == nil || c.presignClient == nil
}

// resolveBucket falls back to the configured default when bucket is empty.
func (c *Client) resolveBucket(bucket string) string {
	if bucket != "" {
		return bucket
	}

	return c.defaultBucket
}

// defaultExpiry reads the configured expiry atomically, falling back when unset.
func (c *Client) defaultExpiry() time.Duration {
	if d := time.Duration(c.presignExpiry.Load()); d > 0 {
		return d
	}

	return defaultPresignDuration
}

// validateExpiry rejects negative durations and durations exceeding the provider limit.
func validateExpiry(expiry time.Duration) error {
	if expiry < 0 || expiry > config.MaxPresignExpiry {
		return fmt.Errorf(errExpiryFmt, contracts.ErrInvalidExpiry, expiry, config.MaxPresignExpiry)
	}

	return nil
}

// resolvePresignExpiry substitutes the default for zero and validates the result.
func (c *Client) resolvePresignExpiry(d time.Duration) (time.Duration, error) {
	expiry := d
	if d == 0 {
		expiry = c.defaultExpiry()
	}

	return expiry, validateExpiry(expiry)
}

// withTimeout leaves the context unbounded when the configured duration is nonpositive.
func withTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if d > 0 {
		return context.WithTimeout(ctx, d)
	}

	return ctx, func() {}
}

// requestContext applies the client's per-request timeout.
func (c *Client) requestContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return withTimeout(ctx, c.requestTimeout)
}
