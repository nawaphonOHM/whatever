// This is the text that must appear at the top of source files.

package orm

import (
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// Query builds a named SELECT statement and its arguments.
	Query = contracts.Query
	// Update builds a named UPDATE statement and its arguments.
	Update = contracts.Update
	// Delete builds a named DELETE statement and its arguments.
	Delete = contracts.Delete
	// Insert builds a named INSERT statement and its arguments.
	Insert = contracts.Insert
	// Check validates a selection of model fields.
	Check = contracts.Check
	// SqlFunctionName identifies a registered SQL function.
	SqlFunctionName = contracts.SqlFunctionName
	// SqlFunctionKind identifies the operation of a named SQL function.
	SqlFunctionKind = contracts.SqlFunctionKind
	// IndexName identifies an index.
	IndexName = contracts.IndexName
	// TableName identifies a table.
	TableName = contracts.TableName
	// QueryColumn identifies a model field used in a query.
	QueryColumn = contracts.QueryColumn
	// Expression represents a condition bound to an expression set.
	Expression = contracts.Expression
	// IdentityKind selects a column's identity generation mode.
	IdentityKind = contracts.IdentityKind
	// QualifiedName identifies a table by schema and name.
	QualifiedName = contracts.QualifiedName
	// IndexOptions configures an index.
	IndexOptions = contracts.IndexOptions
	// CheckSpec describes a table check constraint.
	CheckSpec = contracts.CheckSpec
	// IndexSpec describes a table index.
	IndexSpec = contracts.IndexSpec
	// OhmSelect builds a SELECT clause from model fields.
	OhmSelect = contracts.OhmSelect
	// OhmFrom builds a FROM clause from table names.
	OhmFrom = contracts.OhmFrom
	// OhmWhere applies an expression to a SELECT builder.
	OhmWhere = contracts.OhmWhere
	// OhmEqual1 compares a named column with a value for equality.
	OhmEqual1 = contracts.OhmEqual1
	// OhmEqual2 compares a model field with a value for equality.
	OhmEqual2 = contracts.OhmEqual2
	// OhmEqual3 compares a value with a model field for equality.
	OhmEqual3 = contracts.OhmEqual3
	// OhmEqual4 compares two model fields for equality.
	OhmEqual4 = contracts.OhmEqual4
	// OhmNotEqual1 compares a named column with a value for inequality.
	OhmNotEqual1 = contracts.OhmNotEqual1
	// OhmNotEqual2 compares a model field with a value for inequality.
	OhmNotEqual2 = contracts.OhmNotEqual2
	// OhmNotEqual3 compares a value with a model field for inequality.
	OhmNotEqual3 = contracts.OhmNotEqual3
	// OhmNotEqual4 compares two model fields for inequality.
	OhmNotEqual4 = contracts.OhmNotEqual4
	// OhmMoreThan1 compares a named column with a value using greater-than.
	OhmMoreThan1 = contracts.OhmMoreThan1
	// OhmMoreThan2 compares a model field with a value using greater-than.
	OhmMoreThan2 = contracts.OhmMoreThan2
	// OhmMoreThan3 compares a value with a model field using greater-than.
	OhmMoreThan3 = contracts.OhmMoreThan3
	// OhmMoreThan4 compares two model fields using greater-than.
	OhmMoreThan4 = contracts.OhmMoreThan4
	// OhmLessThan1 compares a named column with a value using less-than.
	OhmLessThan1 = contracts.OhmLessThan1
	// OhmLessThan2 compares a model field with a value using less-than.
	OhmLessThan2 = contracts.OhmLessThan2
	// OhmLessThan3 compares a value with a model field using less-than.
	OhmLessThan3 = contracts.OhmLessThan3
	// OhmLessThan4 compares two model fields using less-than.
	OhmLessThan4 = contracts.OhmLessThan4
	// OhmLike1 matches a named column against a regular expression.
	OhmLike1 = contracts.OhmLike1
	// OhmLike2 matches a model field against a regular expression.
	OhmLike2 = contracts.OhmLike2
	// OhmNotLike1 tests a named column for a non-match against a regular expression.
	OhmNotLike1 = contracts.OhmNotLike1
	// OhmNotLike2 tests a model field for a non-match against a regular expression.
	OhmNotLike2 = contracts.OhmNotLike2
)

const (
	// FunctionUpdate identifies an UPDATE function.
	FunctionUpdate = contracts.FunctionUpdate
	// FunctionDelete identifies a DELETE function.
	FunctionDelete = contracts.FunctionDelete
	// FunctionInsert identifies an INSERT function.
	FunctionInsert = contracts.FunctionInsert
	// IdentityNone disables identity generation.
	IdentityNone = contracts.IdentityNone
	// IdentityByDefault generates an identity unless a value is supplied.
	IdentityByDefault = contracts.IdentityByDefault
	// IdentityAlways always generates an identity.
	IdentityAlways = contracts.IdentityAlways
)
