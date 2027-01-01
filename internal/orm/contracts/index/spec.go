// This is the text that must appear at the top of source files.

// Package index defines index metadata options.
package index

import (
	"reflect"
)

type (
	// Options describes the method, predicate, and uniqueness of an index.
	Options struct {
		Method string
		Where  string
		Unique bool
	}

	// Spec describes a named index over mapped struct fields.
	Spec struct {
		Name    string
		Fields  []reflect.StructField
		Options Options
	}
)
