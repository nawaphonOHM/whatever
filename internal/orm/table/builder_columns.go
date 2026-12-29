package table

func (b *Builder[T]) ColumnType(field, sqlType string) *Builder[T] {
	b.columnTypes[field] = sqlType
	return b
}

func (b *Builder[T]) Default(field, sqlExpr string) *Builder[T] {
	b.defaults[field] = sqlExpr
	return b
}
