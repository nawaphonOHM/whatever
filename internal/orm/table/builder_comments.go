package table

func (b *Builder[T]) Comment(text string) *Builder[T] {
	b.comment = text
	return b
}

func (b *Builder[T]) ColumnComment(field, text string) *Builder[T] {
	b.columnComments[field] = text
	return b
}

func (b *Builder[T]) ConstraintComment(name, text string) *Builder[T] {
	b.constraintComments[name] = text
	return b
}
