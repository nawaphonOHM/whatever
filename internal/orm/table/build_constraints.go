package table

import (
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func resolveCheckSpecs[T contracts.TypedTable](builder *Builder[T]) ([]contracts.CheckSpec, string, error) {
	checks, err := buildCheckSpecs(builder.checkConstraints)
	if err != nil {
		return nil, "", err
	}
	primaryComment, err := applyConstraintComments(checks, builder.primaryKeyName, builder.constraintComments)
	return checks, primaryComment, err
}

func buildCheckSpecs(source map[string]string) ([]contracts.CheckSpec, error) {
	names := constraintNames(source)
	return buildNamedCheckSpecs(names, source)
}

func buildNamedCheckSpecs(names []string, expressions map[string]string) ([]contracts.CheckSpec, error) {
	checks := make([]contracts.CheckSpec, 0, len(names))
	for _, name := range names {
		check, err := buildCheckSpec(name, expressions[name])
		if err != nil {
			return nil, err
		}
		checks = append(checks, check)
	}
	return checks, nil
}

func buildCheckSpec(name, expression string) (contracts.CheckSpec, error) {
	if err := validateCheck(name, expression); err != nil {
		return contracts.CheckSpec{}, err
	}
	return contracts.CheckSpec{Name: name, Expr: expression}, nil
}

func validateCheck(name, expression string) error {
	if !tableIdentifierPattern.MatchString(name) || strings.TrimSpace(expression) == "" {
		return contracts.ErrInvalidConstraint
	}
	return nil
}
