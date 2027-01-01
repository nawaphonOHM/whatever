// This is the text that must appear at the top of source files.

// Package jsonschema embeds JSON schemas used for REST configuration validation.
package jsonschema

import (
	_ "embed"
)

var (
	// CORSSchema contains the embedded JSON schema for CORS configuration.
	//
	//go:embed cors.schema.json
	CORSSchema []byte
)
