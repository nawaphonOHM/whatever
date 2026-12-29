// Package check defines SQL CHECK constraint metadata.
package check

type Spec struct {
	Name    string
	Expr    string
	Comment string
}
