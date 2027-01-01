//go:build testcontainers

// This is the text that must appear at the top of source files.

package storage_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

const (
	// invalidPresignedURLExpiry exceeds the seven-day S3 presigning limit.
	invalidPresignedURLExpiry = 7*24*time.Hour + time.Second
)

func TestLocalStackPresignExpiry(t *testing.T) {
	requireSharedLocalStack(t)

	key := localStackObjectKey(t, "invalid-expiry")
	assertInvalidLocalStackPresignExpiry(t, key, invalidPresignedURLExpiry)
}

func TestLocalStackDeleteAbsentObject(t *testing.T) {
	requireSharedLocalStack(t)

	key := localStackObjectKey(t, "absent-delete")
	_, err := sharedStorage.DeleteObject(t.Context(), storage.DeleteObjectInput{Key: key})
	require.NoError(t, err)
}

// assertInvalidLocalStackPresignExpiry checks both GET and PUT expiry validation.
func assertInvalidLocalStackPresignExpiry(t *testing.T, key string, expiry time.Duration) {
	t.Helper()

	_, err := sharedStorage.PresignGetObject(t.Context(), storage.PresignGetObjectInput{
		Key: key, ExpiresIn: expiry,
	})
	require.ErrorIs(t, err, storage.ErrInvalidExpiry)

	_, err = sharedStorage.PresignPutObject(t.Context(), storage.PresignPutObjectInput{
		Key: key, ExpiresIn: expiry,
	})
	require.ErrorIs(t, err, storage.ErrInvalidExpiry)
}
