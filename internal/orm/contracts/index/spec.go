// Package index defines index metadata options.
package index

import "reflect"

type Options struct {
	Method string
	Where  string
	Unique bool
}

type Spec struct {
	Name    string
	Fields  []reflect.StructField
	Options Options
}
