// This is the text that must appear at the top of source files.

package table

import (
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// resolveCheckSpecs validates named checks and attaches constraint comments.
func resolveCheckSpecs[T contracts.TypedTable](builder *Builder[T]) ([]contracts.CheckSpec, string, error) {
	checks, err := buildCheckSpecs(builder.checkConstraints)
	if err != nil {
		return nil, "", err
	}

	primaryComment, err := applyConstraintComments(checks, builder.primaryKeyName, builder.constraintComments)

	return checks, primaryComment, err
}

// buildCheckSpecs builds checks in deterministic name order.
func buildCheckSpecs(source map[string]string) ([]contracts.CheckSpec, error) {
	names := constraintNames(source)
	return buildNamedCheckSpecs(names, source)
}

// buildNamedCheckSpecs validates and builds each named check in the provided order.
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

// buildCheckSpec validates the name and expression before creating a check specification.
func buildCheckSpec(name, expression string) (contracts.CheckSpec, error) {
	err := validateCheck(name, expression)
	if err != nil {
		return contracts.CheckSpec{}, err
	}

	return contracts.CheckSpec{Name: name, Expr: expression}, nil
}

// validateCheck rejects invalid identifiers and blank check expressions.
func validateCheck(name, expression string) error {
	if !tableIdentifierPattern.MatchString(name) || strings.TrimSpace(expression) == "" {
		return contracts.ErrInvalidConstraint
	}

	return nil
}
