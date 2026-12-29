package table

func (b *Builder[T]) CheckConstraint(name, sqlExpr string) *Builder[T] {
	b.checkConstraints[name] = sqlExpr
	return b
}
