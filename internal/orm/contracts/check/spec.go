// Package check defines SQL CHECK constraint metadata.
package check

type (
	// Spec describes a named SQL CHECK constraint and its optional comment.
	Spec struct {
		Name    string
		Expr    string
		Comment string
	}
)
