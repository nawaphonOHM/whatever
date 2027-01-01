/*
This is the text that must appear at the top of source files.
*/

// Package uuids re-exports the common UUID types and helpers from google/uuid.
package uuids

import (
	"time"

	"github.com/google/uuid"
)

type (
	// UUID is a 128-bit RFC 9562 universally unique identifier.
	UUID = uuid.UUID
	// NullUUID represents a UUID that may be SQL NULL.
	NullUUID = uuid.NullUUID
)

// Nil returns the all-zero UUID.
func Nil() UUID {
	return uuid.Nil
}

// Max returns the all-ones UUID.
func Max() UUID {
	return uuid.Max
}

// New generates a random version 4 UUID. It panics if the system's random
// number generator fails.
func New() UUID {
	return uuid.New()
}

// NewString generates a random version 4 UUID and returns its string form.
func NewString() string {
	return uuid.NewString()
}

// NewRandom generates a random version 4 UUID.
func NewRandom() (UUID, error) {
	return uuid.NewRandom()
}

// NewTimeOrdered creates an RFC 9562 time-ordered UUID. Its first 48 bits
// contain the current Unix timestamp in milliseconds, and the remaining 74
// bits are random. UUIDs generated in the same millisecond are not guaranteed
// to sort in creation order.
func NewTimeOrdered() (UUID, error) {
	const (
		timestampByteCount = 6
		versionByteIndex   = 6
		versionClearMask   = 0x0f
		timeOrderedVersion = 0x70
		bitsPerByte        = 8
	)

	id, err := uuid.NewRandom()
	if err != nil {
		return Nil(), err
	}

	millis := uint64(time.Now().UnixMilli())
	for i := timestampByteCount; i > 0; i-- {
		id[i-1] = byte(millis)

		millis >>= bitsPerByte
	}

	id[versionByteIndex] = id[versionByteIndex]&versionClearMask | timeOrderedVersion

	return id, nil
}

// Parse parses a UUID from its string representation.
func Parse(s string) (UUID, error) {
	return uuid.Parse(s)
}

// ParseBytes parses a UUID from its string representation in bytes.
func ParseBytes(b []byte) (UUID, error) {
	return uuid.ParseBytes(b)
}

// MustParse parses a UUID from its string representation and panics if parsing
// fails.
func MustParse(s string) UUID {
	return uuid.MustParse(s)
}

// FromBytes creates a UUID from a 16-byte slice.
func FromBytes(b []byte) (UUID, error) {
	return uuid.FromBytes(b)
}

// Validate reports whether s is a valid UUID string.
func Validate(s string) error {
	return uuid.Validate(s)
}
