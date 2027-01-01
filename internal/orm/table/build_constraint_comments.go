// This is the text that must appear at the top of source files.

package table

import (
	"slices"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// constraintCommentState tracks comments assigned to checks and the primary key.
	constraintCommentState struct {
		primaryKeyName string
		primaryComment string
		checks         []contracts.CheckSpec
	}
)

// constraintNames returns constraint names in deterministic order.
func constraintNames(source map[string]string) []string {
	names := make([]string, 0, len(source))
	for name := range source {
		names = append(names, name)
	}

	slices.Sort(names)

	return names
}

// applyConstraintComments attaches comments to checks and returns the primary-key comment.
func applyConstraintComments(checks []contracts.CheckSpec, primaryKeyName string,
	comments map[string]string,
) (string, error) {
	state := constraintCommentState{checks: checks, primaryKeyName: primaryKeyName}
	for name, text := range comments {
		err := state.set(name, text)
		if err != nil {
			return "", err
		}
	}

	return state.primaryComment, nil
}

// set attaches a comment to the named primary key or check, rejecting unknown names.
func (state *constraintCommentState) set(name, text string) error {
	if primaryKeyCommentMatches(state.primaryKeyName, name) {
		state.primaryComment = text
		return nil
	}

	index := findCheckSpec(state.checks, name)
	if index < 0 {
		return contracts.ErrUnknownConstraint
	}

	state.checks[index].Comment = text

	return nil
}

// primaryKeyCommentMatches reports whether name identifies the explicitly named primary key.
func primaryKeyCommentMatches(primaryKeyName, name string) bool {
	return name != "" && name == primaryKeyName
}

// findCheckSpec returns the index of the named check, or -1 if it is absent.
func findCheckSpec(checks []contracts.CheckSpec, name string) int {
	for index := range checks {
		if checks[index].Name == name {
			return index
		}
	}

	return -1
}
