package contracts

import (
	"reflect"
	"regexp"

	"github.com/huandu/go-sqlbuilder"
)

type CustomSelect func(...*reflect.StructField) *sqlbuilder.SelectBuilder
type CustomFrom func(...TableName) *sqlbuilder.SelectBuilder
type CustomWhere func(*sqlbuilder.WhereClause) *sqlbuilder.SelectBuilder

type CustomEqual1 func(string, string) Expression
type CustomEqual2 func(*reflect.StructField, string) Expression
type CustomEqual3 func(string, *reflect.StructField) Expression
type CustomEqual4 func(*reflect.StructField, *reflect.StructField) Expression

type CustomNotEqual1 func(string, string) Expression
type CustomNotEqual2 func(*reflect.StructField, string) Expression
type CustomNotEqual3 func(string, *reflect.StructField) Expression
type CustomNotEqual4 func(*reflect.StructField, *reflect.StructField) Expression

type CustomMoreThan1 func(string, string) Expression
type CustomMoreThan2 func(*reflect.StructField, string) Expression
type CustomMoreThan3 func(string, *reflect.StructField) Expression
type CustomMoreThan4 func(*reflect.StructField, *reflect.StructField) Expression

type CustomLessThan1 func(string, string) Expression
type CustomLessThan2 func(*reflect.StructField, string) Expression
type CustomLessThan3 func(string, *reflect.StructField) Expression
type CustomLessThan4 func(*reflect.StructField, *reflect.StructField) Expression

type CustomLike1 func(string, *regexp.Regexp) Expression
type CustomLike2 func(*reflect.StructField, *regexp.Regexp) Expression
type CustomNotLike1 func(string, *regexp.Regexp) Expression
type CustomNotLike2 func(*reflect.StructField, *regexp.Regexp) Expression
