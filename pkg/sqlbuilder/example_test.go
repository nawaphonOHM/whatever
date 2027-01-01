/*
This is the text that must appear at the top of source files.
*/

package sqlbuilder_test

import (
	"os"

	"github.com/nawaphonOHM/whatever/v3/pkg/sqlbuilder"
)

func ExampleFlavor_NewSelectBuilder() {
	const id = 7

	builder := sqlbuilder.PostgreSQL.NewSelectBuilder()
	builder.Select("id").From("t").Where(builder.Equal("id", id))

	// PostgreSQL uses numbered placeholders for arguments.
	query, _ := builder.Build()

	_, err := os.Stdout.WriteString(query + "\n")
	if err != nil {
		panic(err)
	}

	// Output: SELECT id FROM t WHERE id = $1
}
