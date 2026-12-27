package orm_test

import (
	"fmt"
	"reflect"
	"regexp"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
)

type exampleRecord struct {
	Name string `db:"name"`
	ID   int    `db:"id"`
}

func (*exampleRecord) GetTableNameFor(reflect.Type) string { return "example_records" }

func ExampleNewTable() {
	metadata, err := orm.NewTable(&exampleRecord{}).PrimaryKey("ID").NotNull("Name").Build()
	if err != nil {
		printExample(err)
		return
	}
	printExample(metadata.TableName())
	// Output: example_records
}

type exampleDialect struct{}

func (exampleDialect) Flavor() sqlbuilder.Flavor                     { return sqlbuilder.PostgreSQL }
func (exampleDialect) ColumnType(reflect.Type, bool) (string, error) { return "TEXT", nil }
func (exampleDialect) RegexOp(bool) string {
	return "~"
}

func ExampleExpressions() {
	metadata, err := orm.NewTable(&exampleRecord{}).PrimaryKey("ID").Build()
	if err != nil {
		printExample(err)
		return
	}
	builder := sqlbuilder.PostgreSQL.NewSelectBuilder().Select("1")
	set := orm.Expressions(metadata, exampleDialect{}, &builder.Cond)
	condition := set.And(set.Equal1("name", "Ada"), set.Like1("name", regexp.MustCompile("^A")))
	query, args := set.OhmWhere(builder)(condition).Build()
	printExample(query)
	printExample(args)
	// Output:
	// SELECT 1 WHERE ("name" = $1 AND "name" ~ $2)
	// [Ada ^A]
}

func printExample(value any) {
	if _, err := fmt.Println(value); err != nil {
		panic(err)
	}
}
