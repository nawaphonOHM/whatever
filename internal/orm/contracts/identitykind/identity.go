// This is the text that must appear at the top of source files.

// Package identitykind defines generated identity column modes.
package identitykind

type (
	// Kind identifies how a database generates identity values for a column.
	Kind uint8
)

const (
	// None disables identity generation.
	None Kind = iota
	// ByDefault generates values when none is supplied.
	ByDefault
	// Always selects the database's always-generated identity mode.
	Always
)
