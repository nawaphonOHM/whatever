package sqlbuilder_test

import (
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/pkg/sqlbuilder"
)

func ExampleFlavor_NewSelectBuilder() {
	const id = 7

	builder := sqlbuilder.PostgreSQL.NewSelectBuilder()
	builder.Select("id").From("t").Where(builder.Equal("id", id))
	query, _ := builder.Build()
	if _, err := fmt.Println(query); err != nil {
		panic(err)
	}
	// Output: SELECT id FROM t WHERE id = $1
}
