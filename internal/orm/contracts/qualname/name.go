// Package qualname defines a schema-qualified database name.
package qualname

type (
	// Name holds the schema and table components of a database table name.
	Name struct {
		Schema string
		Table  string
	}
)
