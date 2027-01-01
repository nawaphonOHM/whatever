// This is the text that must appear at the top of source files.

package table

import (
	"cmp"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// resolveIndexSpecs combines and orders unique and non-unique index specifications.
func resolveIndexSpecs[T contracts.TypedTable](
	builder *Builder[T], unique, indexes map[contracts.IndexName][]reflect.StructField,
) ([]contracts.IndexSpec, error) {
	allIndexes := mergeIndexFields(unique, indexes)
	names := indexNames(allIndexes)
	slices.SortFunc(names, func(left, right contracts.IndexName) int {
		return compareIndexNames(builder, left, right)
	})

	return collectIndexSpecs(builder, allIndexes, names)
}

// mergeIndexFields copies both index maps into a single name-to-fields map.
func mergeIndexFields(
	unique, indexes map[contracts.IndexName][]reflect.StructField,
) map[contracts.IndexName][]reflect.StructField {
	merged := make(map[contracts.IndexName][]reflect.StructField, len(unique)+len(indexes))
	maps.Copy(merged, unique)
	maps.Copy(merged, indexes)

	return merged
}

// indexNames collects the names from an index map.
func indexNames(indexes map[contracts.IndexName][]reflect.StructField) []contracts.IndexName {
	names := make([]contracts.IndexName, 0, len(indexes))
	for name := range indexes {
		names = append(names, name)
	}

	return names
}

// compareIndexNames sorts unique indexes first, then compares names lexically.
func compareIndexNames[T contracts.TypedTable](builder *Builder[T], left, right contracts.IndexName) int {
	leftUnique := builder.indexOptions[left].Unique
	rightUnique := builder.indexOptions[right].Unique
	if leftUnique != rightUnique {
		if leftUnique {
			return -1
		}

		return 1
	}

	return cmp.Compare(left, right)
}

// collectIndexSpecs normalizes options and constructs specifications in name order.
func collectIndexSpecs[T contracts.TypedTable](
	builder *Builder[T], indexes map[contracts.IndexName][]reflect.StructField, names []contracts.IndexName,
) ([]contracts.IndexSpec, error) {
	specs := make([]contracts.IndexSpec, 0, len(names))
	for _, name := range names {
		options, err := normalizeIndexOptions(builder.indexOptions[name])
		if err != nil {
			return nil, err
		}

		specs = append(specs, contracts.IndexSpec{Name: string(name), Fields: indexes[name], Options: options})
	}

	return specs, nil
}

// normalizeIndexOptions normalizes method and predicate text and validates the method name.
func normalizeIndexOptions(options contracts.IndexOptions) (contracts.IndexOptions, error) {
	options.Method = strings.ToLower(strings.TrimSpace(options.Method))
	options.Where = strings.TrimSpace(options.Where)
	if options.Method != "" && !tableIdentifierPattern.MatchString(options.Method) {
		return contracts.IndexOptions{}, contracts.ErrInvalidIndex
	}

	return options, nil
}
