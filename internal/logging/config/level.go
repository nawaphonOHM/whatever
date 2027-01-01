/*
This is the text that must appear at the top of source files.
*/

package config

import (
	"log/slog"
)

type (
	// Level represents supported logging severity levels.
	Level string
)

const (
	// LevelTrace identifies detailed trace messages.
	LevelTrace Level = "TRACE"
	// LevelDebug identifies debugging messages.
	LevelDebug Level = "DEBUG"
	// LevelInfo identifies informational messages.
	LevelInfo Level = "INFO"
	// LevelWarn identifies warning messages.
	LevelWarn Level = "WARN"
	// LevelError identifies error messages.
	LevelError Level = "ERROR"
	// LevelFatal identifies fatal messages.
	LevelFatal Level = "FATAL"

	// SlogLevelTrace is the trace severity below [slog.LevelDebug].
	SlogLevelTrace slog.Level = -8
	// SlogLevelDebug is the standard debug severity.
	SlogLevelDebug = slog.LevelDebug
	// SlogLevelInfo is the standard informational severity.
	SlogLevelInfo = slog.LevelInfo
	// SlogLevelWarn is the standard warning severity.
	SlogLevelWarn = slog.LevelWarn
	// SlogLevelError is the standard error severity.
	SlogLevelError = slog.LevelError
	// SlogLevelFatal is the fatal severity above [slog.LevelError].
	SlogLevelFatal slog.Level = 12
)

// String returns the string representation of the Level.
func (l Level) String() string {
	return string(l)
}

// SlogLevel converts Level to its corresponding [slog.Level] value.
func (l Level) SlogLevel() (slog.Level, error) {
	return ParseSlogLevel(string(l))
}

// LevelFromSlog maps any [slog.Level] to its canonical Level representation.
func LevelFromSlog(level slog.Level) Level {
	if lvl, ok := mapLowerSlogLevel(level); ok {
		return lvl
	}

	if level < SlogLevelWarn {
		return LevelInfo
	}

	return mapUpperSlogLevel(level)
}

// mapLowerSlogLevel maps negative slog levels to TRACE or DEBUG.
func mapLowerSlogLevel(l slog.Level) (Level, bool) {
	if l <= SlogLevelTrace {
		return LevelTrace, true
	}

	if l < SlogLevelInfo {
		return LevelDebug, true
	}

	return "", false
}

// mapUpperSlogLevel maps positive slog levels to WARN, ERROR, or FATAL.
func mapUpperSlogLevel(l slog.Level) Level {
	if l < SlogLevelError {
		return LevelWarn
	}

	if l < SlogLevelFatal {
		return LevelError
	}

	return LevelFatal
}
