/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"log/slog"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
)

func TestFormatLevelAttr(t *testing.T) {
	tests := []struct {
		input    slog.Attr
		expected slog.Attr
		name     string
	}{
		{
			name:     "slog LevelInfo converted to INFO string",
			input:    slog.Any(slog.LevelKey, slog.LevelInfo),
			expected: slog.String(slog.LevelKey, "INFO"),
		},
		{
			name:     "slog LevelTrace converted to TRACE string",
			input:    slog.Any(slog.LevelKey, config.SlogLevelTrace),
			expected: slog.String(slog.LevelKey, "TRACE"),
		},
		{
			name:     "slog LevelDebug converted to DEBUG string",
			input:    slog.Any(slog.LevelKey, slog.LevelDebug),
			expected: slog.String(slog.LevelKey, "DEBUG"),
		},
		{
			name:     "slog LevelWarn converted to WARN string",
			input:    slog.Any(slog.LevelKey, slog.LevelWarn),
			expected: slog.String(slog.LevelKey, "WARN"),
		},
		{
			name:     "slog LevelError converted to ERROR string",
			input:    slog.Any(slog.LevelKey, slog.LevelError),
			expected: slog.String(slog.LevelKey, "ERROR"),
		},
		{
			name:     "slog LevelFatal converted to FATAL string",
			input:    slog.Any(slog.LevelKey, config.SlogLevelFatal),
			expected: slog.String(slog.LevelKey, "FATAL"),
		},
		{
			name:     "non-level value passes through unchanged",
			input:    slog.String(slog.LevelKey, "already-string"),
			expected: slog.String(slog.LevelKey, "already-string"),
		},
	}

	for i := range tests {
		tt := &tests[i]
		t.Run(tt.name, func(t *testing.T) {
			res := FormatLevelAttr(tt.input)
			assert.Equal(t, tt.expected, res)
		})
	}
}

func TestBuildReplaceAttr_NilCustom(t *testing.T) {
	replacer := BuildReplaceAttr(nil)

	levelAttr := replacer(nil, slog.Any(slog.LevelKey, slog.LevelWarn))
	assert.Equal(t, slog.String(slog.LevelKey, "WARN"), levelAttr)

	msgAttr := replacer(nil, slog.String("msg", "hello world"))
	assert.Equal(t, slog.String("msg", "hello world"), msgAttr)

	flagAttr := replacer([]string{"group1"}, slog.Bool("active", true))
	assert.Equal(t, slog.Bool("active", true), flagAttr)
}

func TestBuildReplaceAttr_CustomChained(t *testing.T) {
	custom := func(groups []string, attr slog.Attr) slog.Attr {
		assert.Equal(t, []string{"grp"}, groups)

		if attr.Key == slog.LevelKey {
			return slog.String(attr.Key, "PREFIX_"+attr.Value.String())
		}

		return attr
	}

	replacer := BuildReplaceAttr(custom)
	levelRes := replacer([]string{"grp"}, slog.Any(slog.LevelKey, slog.LevelInfo))
	assert.Equal(t, slog.String(slog.LevelKey, "PREFIX_INFO"), levelRes)
}

func TestBuildReplaceAttr_CustomChainedNonLevel(t *testing.T) {
	custom := func(groups []string, attr slog.Attr) slog.Attr {
		assert.Empty(t, groups)

		if attr.Key == "password" {
			return slog.String(attr.Key, "[REDACTED]")
		}

		return attr
	}

	replacer := BuildReplaceAttr(custom)
	secretRes := replacer(nil, slog.String("password", "supersecret"))
	assert.Equal(t, slog.String("password", "[REDACTED]"), secretRes)
}
