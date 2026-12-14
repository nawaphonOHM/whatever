package expr

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

const (
	equalOperator    = "="
	notEqualOperator = "<>"
	moreThanOperator = ">"
	lessThanOperator = "<"
)

func (s *Set) Equal1(left, right string) contracts.Expression {
	return s.nameValue(left, right, equalOperator)
}
func (s *Set) Equal2(left *reflect.StructField, right string) contracts.Expression {
	return s.fieldValue(left, right, equalOperator)
}
func (s *Set) Equal3(left string, right *reflect.StructField) contracts.Expression {
	return s.valueField(left, right, equalOperator)
}
func (s *Set) Equal4(left, right *reflect.StructField) contracts.Expression {
	return s.fields(left, right, equalOperator)
}

func (s *Set) NotEqual1(left, right string) contracts.Expression {
	return s.nameValue(left, right, notEqualOperator)
}
func (s *Set) NotEqual2(left *reflect.StructField, right string) contracts.Expression {
	return s.fieldValue(left, right, notEqualOperator)
}
func (s *Set) NotEqual3(left string, right *reflect.StructField) contracts.Expression {
	return s.valueField(left, right, notEqualOperator)
}
func (s *Set) NotEqual4(left, right *reflect.StructField) contracts.Expression {
	return s.fields(left, right, notEqualOperator)
}

func (s *Set) MoreThan1(left, right string) contracts.Expression {
	return s.nameValue(left, right, moreThanOperator)
}
func (s *Set) MoreThan2(left *reflect.StructField, right string) contracts.Expression {
	return s.fieldValue(left, right, moreThanOperator)
}
func (s *Set) MoreThan3(left string, right *reflect.StructField) contracts.Expression {
	return s.valueField(left, right, moreThanOperator)
}
func (s *Set) MoreThan4(left, right *reflect.StructField) contracts.Expression {
	return s.fields(left, right, moreThanOperator)
}

func (s *Set) LessThan1(left, right string) contracts.Expression {
	return s.nameValue(left, right, lessThanOperator)
}
func (s *Set) LessThan2(left *reflect.StructField, right string) contracts.Expression {
	return s.fieldValue(left, right, lessThanOperator)
}
func (s *Set) LessThan3(left string, right *reflect.StructField) contracts.Expression {
	return s.valueField(left, right, lessThanOperator)
}
func (s *Set) LessThan4(left, right *reflect.StructField) contracts.Expression {
	return s.fields(left, right, lessThanOperator)
}
