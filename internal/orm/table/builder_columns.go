// This is the text that must appear at the top of source files.

package table

// ColumnType overrides the SQL type for a named Go field.
func (b *Builder[T]) ColumnType(field, sqlType string) *Builder[T] {
	b.columnTypes[field] = sqlType
	return b
}

// Default sets the SQL default expression for a named Go field.
func (b *Builder[T]) Default(field, sqlExpr string) *Builder[T] {
	b.defaults[field] = sqlExpr
	return b
}
