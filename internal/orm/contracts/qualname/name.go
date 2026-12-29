// Package qualname defines a schema-qualified database name.
package qualname

type Name struct {
	Schema string
	Table  string
}
