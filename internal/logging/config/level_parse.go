/*
This is the text that must appear at the top of source files.
*/

package config

import (
	"fmt"
	"log/slog"
	"strings"
)

// ParseLevel parses a case-insensitive string into a Level.
func ParseLevel(input string) (Level, error) {
	trimmed := strings.ToLower(strings.TrimSpace(input))
	if trimmed == "" {
		return LevelInfo, nil
	}

	if lvl, _, ok := matchLevel(trimmed); ok {
		return lvl, nil
	}

	return "", fmt.Errorf("%w: %q (supported: TRACE, DEBUG, INFO, WARN, ERROR, FATAL)", ErrInvalidLevel, input)
}

// ParseSlogLevel parses a case-insensitive string into a [slog.Level].
func ParseSlogLevel(input string) (slog.Level, error) {
	trimmed := strings.ToLower(strings.TrimSpace(input))
	if trimmed == "" {
		return SlogLevelInfo, nil
	}

	if _, slvl, ok := matchLevel(trimmed); ok {
		return slvl, nil
	}

	return 0, fmt.Errorf("%w: %q (supported: TRACE, DEBUG, INFO, WARN, ERROR, FATAL)", ErrInvalidLevel, input)
}

// matchTraceDebug maps trace and debug names to their levels.
func matchTraceDebug(norm string) (Level, slog.Level, bool) {
	if norm == "trace" {
		return LevelTrace, SlogLevelTrace, true
	}

	if norm == "debug" {
		return LevelDebug, SlogLevelDebug, true
	}

	return "", 0, false
}

// isWarn recognizes warning aliases.
func isWarn(norm string) bool {
	return norm == "warn" || norm == "warning"
}

// matchInfoWarn maps info and warning names to their levels.
func matchInfoWarn(norm string) (Level, slog.Level, bool) {
	if norm == "info" {
		return LevelInfo, SlogLevelInfo, true
	}

	if isWarn(norm) {
		return LevelWarn, SlogLevelWarn, true
	}

	return "", 0, false
}

// isFatalString recognizes fatal level aliases.
func isFatalString(norm string) bool {
	switch norm {
	case "fatal", "critical", "crit", "panic":
		return true
	}

	return false
}

// matchErrorFatal maps error and fatal names to their levels.
func matchErrorFatal(norm string) (Level, slog.Level, bool) {
	if norm == "error" {
		return LevelError, SlogLevelError, true
	}

	if isFatalString(norm) {
		return LevelFatal, SlogLevelFatal, true
	}

	return "", 0, false
}

// matchLevel maps normalized level names to both representations.
func matchLevel(norm string) (Level, slog.Level, bool) {
	if lvl, slvl, ok := matchTraceDebug(norm); ok {
		return lvl, slvl, true
	}

	if lvl, slvl, ok := matchInfoWarn(norm); ok {
		return lvl, slvl, true
	}

	return matchErrorFatal(norm)
}
