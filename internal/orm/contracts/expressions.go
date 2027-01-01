// This is the text that must appear at the top of source files.

package contracts

import (
	"reflect"
	"regexp"

	"github.com/huandu/go-sqlbuilder"
)

type (
	// OhmSelect starts a SELECT using mapped fields.
	OhmSelect func(...*reflect.StructField) *sqlbuilder.SelectBuilder
	// OhmFrom starts a SELECT using the named tables.
	OhmFrom func(...TableName) *sqlbuilder.SelectBuilder
	// OhmWhere adds an expression to a SELECT builder.
	OhmWhere func(Expression) *sqlbuilder.SelectBuilder

	// OhmEqual1 compares a column name and value for equality.
	OhmEqual1 func(string, string) Expression
	// OhmEqual2 compares a mapped field and value for equality.
	OhmEqual2 func(*reflect.StructField, string) Expression
	// OhmEqual3 compares a value and mapped field for equality.
	OhmEqual3 func(string, *reflect.StructField) Expression
	// OhmEqual4 compares two mapped fields for equality.
	OhmEqual4 func(*reflect.StructField, *reflect.StructField) Expression

	// OhmNotEqual1 compares a column name and value for inequality.
	OhmNotEqual1 func(string, string) Expression
	// OhmNotEqual2 compares a mapped field and value for inequality.
	OhmNotEqual2 func(*reflect.StructField, string) Expression
	// OhmNotEqual3 compares a value and mapped field for inequality.
	OhmNotEqual3 func(string, *reflect.StructField) Expression
	// OhmNotEqual4 compares two mapped fields for inequality.
	OhmNotEqual4 func(*reflect.StructField, *reflect.StructField) Expression

	// OhmMoreThan1 compares whether a named column is greater than a value.
	OhmMoreThan1 func(string, string) Expression
	// OhmMoreThan2 compares whether a mapped field is greater than a value.
	OhmMoreThan2 func(*reflect.StructField, string) Expression
	// OhmMoreThan3 compares whether a value is greater than a mapped field.
	OhmMoreThan3 func(string, *reflect.StructField) Expression
	// OhmMoreThan4 compares whether one mapped field is greater than another.
	OhmMoreThan4 func(*reflect.StructField, *reflect.StructField) Expression

	// OhmLessThan1 compares whether a named column is less than a value.
	OhmLessThan1 func(string, string) Expression
	// OhmLessThan2 compares whether a mapped field is less than a value.
	OhmLessThan2 func(*reflect.StructField, string) Expression
	// OhmLessThan3 compares whether a value is less than a mapped field.
	OhmLessThan3 func(string, *reflect.StructField) Expression
	// OhmLessThan4 compares whether one mapped field is less than another.
	OhmLessThan4 func(*reflect.StructField, *reflect.StructField) Expression

	// OhmLike1 matches a named column against a regular expression.
	OhmLike1 func(string, *regexp.Regexp) Expression
	// OhmLike2 matches a mapped field against a regular expression.
	OhmLike2 func(*reflect.StructField, *regexp.Regexp) Expression
	// OhmNotLike1 tests a named column against a negated regular expression.
	OhmNotLike1 func(string, *regexp.Regexp) Expression
	// OhmNotLike2 tests a mapped field against a negated regular expression.
	OhmNotLike2 func(*reflect.StructField, *regexp.Regexp) Expression
)
