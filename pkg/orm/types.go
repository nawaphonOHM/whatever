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
type IdentityKind = contracts.IdentityKind
type QualifiedName = contracts.QualifiedName
type IndexOptions = contracts.IndexOptions
type CheckSpec = contracts.CheckSpec
type IndexSpec = contracts.IndexSpec

type OhmSelect = contracts.OhmSelect
type OhmFrom = contracts.OhmFrom
type OhmWhere = contracts.OhmWhere

type OhmEqual1 = contracts.OhmEqual1
type OhmEqual2 = contracts.OhmEqual2
type OhmEqual3 = contracts.OhmEqual3
type OhmEqual4 = contracts.OhmEqual4
type OhmNotEqual1 = contracts.OhmNotEqual1
type OhmNotEqual2 = contracts.OhmNotEqual2
type OhmNotEqual3 = contracts.OhmNotEqual3
type OhmNotEqual4 = contracts.OhmNotEqual4
type OhmMoreThan1 = contracts.OhmMoreThan1
type OhmMoreThan2 = contracts.OhmMoreThan2
type OhmMoreThan3 = contracts.OhmMoreThan3
type OhmMoreThan4 = contracts.OhmMoreThan4
type OhmLessThan1 = contracts.OhmLessThan1
type OhmLessThan2 = contracts.OhmLessThan2
type OhmLessThan3 = contracts.OhmLessThan3
type OhmLessThan4 = contracts.OhmLessThan4
type OhmLike1 = contracts.OhmLike1
type OhmLike2 = contracts.OhmLike2
type OhmNotLike1 = contracts.OhmNotLike1
type OhmNotLike2 = contracts.OhmNotLike2

const (
	FunctionUpdate    = contracts.FunctionUpdate
	FunctionDelete    = contracts.FunctionDelete
	FunctionInsert    = contracts.FunctionInsert
	IdentityNone      = contracts.IdentityNone
	IdentityByDefault = contracts.IdentityByDefault
	IdentityAlways    = contracts.IdentityAlways
)
