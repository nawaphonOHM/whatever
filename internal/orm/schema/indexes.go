package schema

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

type indexSpec struct {
	name   contracts.IndexName
	fields []reflect.StructField
	unique bool
}

func createIndexes[T contracts.TypedTable](metadata *table.Metadata[T], dialect contracts.Dialect) ([]string, error) {
	specs := append(indexSpecs(metadata.UniqueKeys(), true), indexSpecs(metadata.Indexes(), false)...)
	statements := make([]string, 0, len(specs))
	for _, spec := range specs {
		statement, err := indexSQL(metadata.TableName(), spec, dialect.Flavor())
		if err != nil {
			return nil, err
		}
		statements = append(statements, statement)
	}
	return statements, nil
}

func indexSpecs(indexes map[contracts.IndexName][]reflect.StructField, unique bool) []indexSpec {
	names := make([]contracts.IndexName, 0, len(indexes))
	for name := range indexes {
		names = append(names, name)
	}
	slices.Sort(names)
	specs := make([]indexSpec, 0, len(names))
	for _, name := range names {
		specs = append(specs, indexSpec{name: name, fields: indexes[name], unique: unique})
	}
	return specs
}

func indexSQL(tableName string, spec indexSpec, flavor sqlbuilder.Flavor) (string, error) {
	columns, err := indexColumns(spec.fields, flavor)
	if err != nil {
		return "", err
	}
	unique := ""
	if spec.unique {
		unique = "UNIQUE "
	}
	return fmt.Sprintf("CREATE %sINDEX IF NOT EXISTS %s ON %s (%s)", unique,
		flavor.Quote(string(spec.name)), flavor.Quote(tableName), strings.Join(columns, ", ")), nil
}

func indexColumns(fields []reflect.StructField, flavor sqlbuilder.Flavor) ([]string, error) {
	columns := make([]string, 0, len(fields))
	for _, field := range fields {
		column, err := fieldmap.Column(field)
		if err != nil {
			return nil, err
		}
		columns = append(columns, flavor.Quote(column))
	}
	return columns, nil
}
