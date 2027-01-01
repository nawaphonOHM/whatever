// This is the text that must appear at the top of source files.

package table

// CheckConstraint declares a named, trusted developer-supplied SQL check expression.
func (b *Builder[T]) CheckConstraint(name, sqlExpr string) *Builder[T] {
	b.checkConstraints[name] = sqlExpr
	return b
}
