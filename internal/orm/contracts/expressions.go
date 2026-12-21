package contracts

import (
	"reflect"
	"regexp"

	"github.com/huandu/go-sqlbuilder"
)

type OhmSelect func(...*reflect.StructField) *sqlbuilder.SelectBuilder
type OhmFrom func(...TableName) *sqlbuilder.SelectBuilder
type OhmWhere func(*sqlbuilder.WhereClause) *sqlbuilder.SelectBuilder

type OhmEqual1 func(string, string) Expression
type OhmEqual2 func(*reflect.StructField, string) Expression
type OhmEqual3 func(string, *reflect.StructField) Expression
type OhmEqual4 func(*reflect.StructField, *reflect.StructField) Expression

type OhmNotEqual1 func(string, string) Expression
type OhmNotEqual2 func(*reflect.StructField, string) Expression
type OhmNotEqual3 func(string, *reflect.StructField) Expression
type OhmNotEqual4 func(*reflect.StructField, *reflect.StructField) Expression

type OhmMoreThan1 func(string, string) Expression
type OhmMoreThan2 func(*reflect.StructField, string) Expression
type OhmMoreThan3 func(string, *reflect.StructField) Expression
type OhmMoreThan4 func(*reflect.StructField, *reflect.StructField) Expression

type OhmLessThan1 func(string, string) Expression
type OhmLessThan2 func(*reflect.StructField, string) Expression
type OhmLessThan3 func(string, *reflect.StructField) Expression
type OhmLessThan4 func(*reflect.StructField, *reflect.StructField) Expression

type OhmLike1 func(string, *regexp.Regexp) Expression
type OhmLike2 func(*reflect.StructField, *regexp.Regexp) Expression
type OhmNotLike1 func(string, *regexp.Regexp) Expression
type OhmNotLike2 func(*reflect.StructField, *regexp.Regexp) Expression
