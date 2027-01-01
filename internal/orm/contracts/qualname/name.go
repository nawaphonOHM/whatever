// This is the text that must appear at the top of source files.

// Package qualname defines a schema-qualified database name.
package qualname

type (
	// Name holds the schema and table components of a database table name.
	Name struct {
		Schema string
		Table  string
	}
)
