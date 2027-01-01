/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"fmt"
	"log/slog"
)

// logArgPairSize is the number of arguments consumed by a key-value pair.
const (
	logArgPairSize = 2
)

// argsToAttrs converts log arguments into attributes for the central worker.
// A standalone attribute consumes one argument; other entries consume a key-value pair when available.
func argsToAttrs(args []any) []slog.Attr {
	if len(args) == 0 {
		return nil
	}

	attrs := make([]slog.Attr, 0, (len(args)+1)/logArgPairSize)
	for i := 0; i < len(args); {
		attr, step := attrAt(args, i)

		attrs = append(attrs, attr)

		i += step
	}

	return attrs
}

// attrAt converts the argument at index and returns the number of arguments consumed.
func attrAt(args []any, index int) (slog.Attr, int) {
	if attr, ok := args[index].(slog.Attr); ok {
		return attr, 1
	}

	if key, ok := args[index].(string); ok {
		return stringAttr(args, index, key)
	}

	return genericAttr(args, index)
}

// stringAttr pairs a string key with its value or records an unmatched key as !BADKEY.
func stringAttr(args []any, index int, key string) (slog.Attr, int) {
	if index+1 < len(args) {
		return slog.Any(key, args[index+1]), logArgPairSize
	}

	return slog.String("!BADKEY", key), 1
}

// genericAttr stringifies a non-string key or records an unmatched argument as !EXTRA.
func genericAttr(args []any, index int) (slog.Attr, int) {
	if index+1 < len(args) {
		return slog.Any(fmt.Sprintf("%v", args[index]), args[index+1]), logArgPairSize
	}

	return slog.Any("!EXTRA", args[index]), 1
}
