// This is the text that must appear at the top of source files.

package table

// Comment sets the table comment.
func (b *Builder[T]) Comment(text string) *Builder[T] {
	b.comment = text
	return b
}

// ColumnComment sets the comment for a named Go field's column.
func (b *Builder[T]) ColumnComment(field, text string) *Builder[T] {
	b.columnComments[field] = text
	return b
}

// ConstraintComment sets the comment for a named check or primary-key constraint.
func (b *Builder[T]) ConstraintComment(name, text string) *Builder[T] {
	b.constraintComments[name] = text
	return b
}
