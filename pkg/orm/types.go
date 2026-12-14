package orm

import "github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"

type Query = contracts.Query
type Update = contracts.Update
type Delete = contracts.Delete
type Insert = contracts.Insert
type Check = contracts.Check
type SqlFunctionName = contracts.SqlFunctionName
type SqlFunctionKind = contracts.SqlFunctionKind
type IndexName = contracts.IndexName
type TableName = contracts.TableName
type QueryColumn = contracts.QueryColumn
type Expression = contracts.Expression

type CustomSelect = contracts.CustomSelect
type CustomFrom = contracts.CustomFrom
type CustomWhere = contracts.CustomWhere

type CustomEqual1 = contracts.CustomEqual1
type CustomEqual2 = contracts.CustomEqual2
type CustomEqual3 = contracts.CustomEqual3
type CustomEqual4 = contracts.CustomEqual4
type CustomNotEqual1 = contracts.CustomNotEqual1
type CustomNotEqual2 = contracts.CustomNotEqual2
type CustomNotEqual3 = contracts.CustomNotEqual3
type CustomNotEqual4 = contracts.CustomNotEqual4
type CustomMoreThan1 = contracts.CustomMoreThan1
type CustomMoreThan2 = contracts.CustomMoreThan2
type CustomMoreThan3 = contracts.CustomMoreThan3
type CustomMoreThan4 = contracts.CustomMoreThan4
type CustomLessThan1 = contracts.CustomLessThan1
type CustomLessThan2 = contracts.CustomLessThan2
type CustomLessThan3 = contracts.CustomLessThan3
type CustomLessThan4 = contracts.CustomLessThan4
type CustomLike1 = contracts.CustomLike1
type CustomLike2 = contracts.CustomLike2
type CustomNotLike1 = contracts.CustomNotLike1
type CustomNotLike2 = contracts.CustomNotLike2

const (
	FunctionUpdate = contracts.FunctionUpdate
	FunctionDelete = contracts.FunctionDelete
	FunctionInsert = contracts.FunctionInsert
)
