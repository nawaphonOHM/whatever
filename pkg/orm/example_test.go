package orm_test

import (
	"fmt"
	"reflect"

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

func printExample(value any) {
	if _, err := fmt.Println(value); err != nil {
		panic(err)
	}
}
