// Package uuids re-exports the common UUID types and helpers from google/uuid.
package uuids

import (
	"time"

	guuid "github.com/google/uuid"
)

const (
	timestampByteCount = 6
	versionByteIndex   = 6
	versionClearMask   = 0x0f
	timeOrderedVersion = 0x70
	bitsPerByte        = 8
)

// UUID is a 128-bit RFC 9562 universally unique identifier.
type UUID = guuid.UUID

// NullUUID represents a UUID that may be SQL NULL.
type NullUUID = guuid.NullUUID

var (
	// Nil is the all-zero UUID.
	Nil = guuid.Nil
	// Max is the all-ones UUID.
	Max = guuid.Max
)

// New generates a random version 4 UUID. It panics if the system's random
// number generator fails.
func New() UUID {
	return guuid.New()
}

// NewString generates a random version 4 UUID and returns its string form.
func NewString() string {
	return guuid.NewString()
}

// NewRandom generates a random version 4 UUID.
func NewRandom() (UUID, error) {
	return guuid.NewRandom()
}

// NewTimeOrdered creates an RFC 9562 time-ordered UUID. Its first 48 bits
// contain the current Unix timestamp in milliseconds, and the remaining 74
// bits are random. UUIDs generated in the same millisecond are not guaranteed
// to sort in creation order.
func NewTimeOrdered() (UUID, error) {
	id, err := guuid.NewRandom()
	if err != nil {
		return Nil, err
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
	return guuid.Parse(s)
}

// ParseBytes parses a UUID from its string representation in bytes.
func ParseBytes(b []byte) (UUID, error) {
	return guuid.ParseBytes(b)
}

// MustParse parses a UUID from its string representation and panics if parsing
// fails.
func MustParse(s string) UUID {
	return guuid.MustParse(s)
}

// FromBytes creates a UUID from a 16-byte slice.
func FromBytes(b []byte) (UUID, error) {
	return guuid.FromBytes(b)
}

// Validate reports whether s is a valid UUID string.
func Validate(s string) error {
	return guuid.Validate(s)
}
