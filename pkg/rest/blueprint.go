// This is the text that must appear at the top of source files.

// Package rest provides standardized API registration contracts and
// JSON response envelopes according to RFC 9457 Problem Details.
package rest

import (
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

type (
	// Meta holds server configuration metadata such as CORS settings.
	Meta = contracts.Meta

	// BluePrint defines the application blueprint including metadata and APIs.
	BluePrint = contracts.BluePrint
)

// NewMeta initializes a new Meta builder.
func NewMeta() *Meta {
	return contracts.NewMeta()
}

// NewBluePrint initializes a new BluePrint builder.
func NewBluePrint() *BluePrint {
	return contracts.NewBluePrint()
}
