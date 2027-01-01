/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

const (
	// panicPrefix distinguishes recovered panics from ordinary marshaling errors in output.
	panicPrefix = "!PANIC:"
)

// recoveredPanicError: This formats a recovered panic value for log output.
type recoveredPanicError struct {
	value any
}

// Error returns a stable marker for the recovered panic value.
func (panicErr recoveredPanicError) Error() string {
	return fmt.Sprintf("%s %v", panicPrefix, panicErr.value)
}

// isJSONMarshaler reports whether a value has custom JSON encoding.
func isJSONMarshaler(v any) bool {
	_, ok := v.(json.Marshaler)
	return ok
}

// isTypedNil detects nil values hidden inside an interface without panicking on other kinds.
func isTypedNil(v any) bool {
	value := reflect.ValueOf(v)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

// marshalLeaf converts a value to JSON, turning a marshaler panic into an error.
func marshalLeaf(input any) (value any, err error) {
	defer func() {
		if r := recover(); r != nil {
			value, err = nil, recoveredPanicError{value: r}
		}
	}()

	data, marshalErr := json.Marshal(input)
	if marshalErr != nil {
		return nil, marshalErr
	}

	return json.RawMessage(data), nil
}

// safeErrorText converts a panic in Error into the same panic marker used by marshaling.
func safeErrorText(err error) (text string) {
	defer func() {
		if r := recover(); r != nil {
			text = fmt.Sprintf("%s %v", panicPrefix, r)
		}
	}()

	return err.Error()
}

// formatErrorObject prefers custom JSON for an error and falls back to its safe error text.
func formatErrorObject(err error, raw any) (any, bool) {
	if isJSONMarshaler(raw) {
		value, mErr := marshalLeaf(raw)
		if mErr == nil {
			return value, true
		}
	}

	return safeErrorText(err), true
}

// formatMarshalError preserves panic markers and prefixes ordinary errors for log output.
func formatMarshalError(err error) string {
	if strings.HasPrefix(err.Error(), panicPrefix) {
		return err.Error()
	}

	return "!ERROR:" + err.Error()
}

// safeMarshalValue replaces marshaling failures with a printable marker instead of dropping the record.
func safeMarshalValue(v any) any {
	if v == nil {
		return nil
	}

	value, err := marshalLeaf(v)
	if err != nil {
		return formatMarshalError(err)
	}

	return value
}
