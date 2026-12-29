package table

import (
	"slices"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func constraintNames(source map[string]string) []string {
	names := make([]string, 0, len(source))
	for name := range source {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func applyConstraintComments(checks []contracts.CheckSpec, primaryKeyName string,
	comments map[string]string,
) (string, error) {
	state := constraintCommentState{checks: checks, primaryKeyName: primaryKeyName}
	for name, text := range comments {
		if err := state.set(name, text); err != nil {
			return "", err
		}
	}
	return state.primaryComment, nil
}

type constraintCommentState struct {
	primaryKeyName string
	primaryComment string
	checks         []contracts.CheckSpec
}

func (s *constraintCommentState) set(name, text string) error {
	if primaryKeyCommentMatches(s.primaryKeyName, name) {
		s.primaryComment = text
		return nil
	}
	index := findCheckSpec(s.checks, name)
	if index < 0 {
		return contracts.ErrUnknownConstraint
	}
	s.checks[index].Comment = text
	return nil
}

func primaryKeyCommentMatches(primaryKeyName, name string) bool {
	return name != "" && name == primaryKeyName
}

func findCheckSpec(checks []contracts.CheckSpec, name string) int {
	for index := range checks {
		if checks[index].Name == name {
			return index
		}
	}
	return -1
}
