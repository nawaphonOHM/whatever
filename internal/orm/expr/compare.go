// This is the text that must appear at the top of source files.

package expr

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

const (
	// equalOperator compares operands for equality.
	equalOperator = "="
	// notEqualOperator compares operands for inequality.
	notEqualOperator = "<>"
	// moreThanOperator compares whether the left operand is greater.
	moreThanOperator = ">"
	// lessThanOperator compares whether the left operand is smaller.
	lessThanOperator = "<"
)

// Equal1 compares a named column with a bound value for equality.
func (set *Set) Equal1(left, right string) contracts.Expression {
	return set.nameValue(left, right, equalOperator)
}

// Equal2 compares a mapped field with a bound value for equality.
func (set *Set) Equal2(left *reflect.StructField, right string) contracts.Expression {
	return set.fieldValue(left, right, equalOperator)
}

// Equal3 compares a bound value with a mapped field for equality.
func (set *Set) Equal3(left string, right *reflect.StructField) contracts.Expression {
	return set.valueField(left, right, equalOperator)
}

// Equal4 compares two mapped fields for equality.
func (set *Set) Equal4(left, right *reflect.StructField) contracts.Expression {
	return set.fields(left, right, equalOperator)
}

// NotEqual1 compares a named column with a bound value for inequality.
func (set *Set) NotEqual1(left, right string) contracts.Expression {
	return set.nameValue(left, right, notEqualOperator)
}

// NotEqual2 compares a mapped field with a bound value for inequality.
func (set *Set) NotEqual2(left *reflect.StructField, right string) contracts.Expression {
	return set.fieldValue(left, right, notEqualOperator)
}

// NotEqual3 compares a bound value with a mapped field for inequality.
func (set *Set) NotEqual3(left string, right *reflect.StructField) contracts.Expression {
	return set.valueField(left, right, notEqualOperator)
}

// NotEqual4 compares two mapped fields for inequality.
func (set *Set) NotEqual4(left, right *reflect.StructField) contracts.Expression {
	return set.fields(left, right, notEqualOperator)
}

// MoreThan1 compares whether a named column is greater than a bound value.
func (set *Set) MoreThan1(left, right string) contracts.Expression {
	return set.nameValue(left, right, moreThanOperator)
}

// MoreThan2 compares whether a mapped field is greater than a bound value.
func (set *Set) MoreThan2(left *reflect.StructField, right string) contracts.Expression {
	return set.fieldValue(left, right, moreThanOperator)
}

// MoreThan3 compares whether a bound value is greater than a mapped field.
func (set *Set) MoreThan3(left string, right *reflect.StructField) contracts.Expression {
	return set.valueField(left, right, moreThanOperator)
}

// MoreThan4 compares whether the left mapped field is greater than the right.
func (set *Set) MoreThan4(left, right *reflect.StructField) contracts.Expression {
	return set.fields(left, right, moreThanOperator)
}

// LessThan1 compares whether a named column is less than a bound value.
func (set *Set) LessThan1(left, right string) contracts.Expression {
	return set.nameValue(left, right, lessThanOperator)
}

// LessThan2 compares whether a mapped field is less than a bound value.
func (set *Set) LessThan2(left *reflect.StructField, right string) contracts.Expression {
	return set.fieldValue(left, right, lessThanOperator)
}

// LessThan3 compares whether a bound value is less than a mapped field.
func (set *Set) LessThan3(left string, right *reflect.StructField) contracts.Expression {
	return set.valueField(left, right, lessThanOperator)
}

// LessThan4 compares whether the left mapped field is less than the right.
func (set *Set) LessThan4(left, right *reflect.StructField) contracts.Expression {
	return set.fields(left, right, lessThanOperator)
}
