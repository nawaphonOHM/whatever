/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"io"
	"log/slog"
	"os"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
)

type (
	// ReplaceAttrFunc specifies a function to modify attributes before logging.
	ReplaceAttrFunc = func([]string, slog.Attr) slog.Attr
)

// FormatLevelAttr converts a [slog.Level] value to its canonical Level string representation.
func FormatLevelAttr(attr slog.Attr) slog.Attr {
	l, ok := attr.Value.Any().(slog.Level)
	if !ok {
		return attr
	}

	attr.Value = slog.StringValue(string(config.LevelFromSlog(l)))

	return attr
}

// BuildReplaceAttr creates a ReplaceAttr function that standardizes level names
// and executes any custom user ReplaceAttr chain.
func BuildReplaceAttr(custom ReplaceAttrFunc) ReplaceAttrFunc {
	return func(groups []string, attr slog.Attr) slog.Attr {
		if attr.Key == slog.LevelKey {
			attr = FormatLevelAttr(attr)
		}

		if custom != nil {
			return custom(groups, attr)
		}

		return attr
	}
}

// BuildHandlerOptions prepares [slog.HandlerOptions] from config.Config.
func BuildHandlerOptions(cfg *config.Config, customReplaceAttr ReplaceAttrFunc) *slog.HandlerOptions {
	slogLevel := config.SlogLevelInfo

	var addSource bool

	if cfg != nil {
		lvl, err := cfg.ParsedSlogLevel()
		if err == nil {
			slogLevel = lvl
		}

		addSource = cfg.AddSource
	}

	return &slog.HandlerOptions{
		Level:       slogLevel,
		AddSource:   addSource,
		ReplaceAttr: BuildReplaceAttr(customReplaceAttr),
	}
}

// BuildBaseHandler constructs a JSON or text [slog.Handler] based on Config and output writer.
func BuildBaseHandler(cfg *config.Config, out io.Writer, customReplaceAttr ReplaceAttrFunc) slog.Handler {
	targetOut := out
	if targetOut == nil {
		targetOut = os.Stdout
	}

	opts := BuildHandlerOptions(cfg, customReplaceAttr)
	if resolveBaseFormat(cfg) == config.FormatJSON {
		return slog.NewJSONHandler(targetOut, opts)
	}

	return slog.NewTextHandler(targetOut, opts)
}

// BuildHandler creates the full [slog.Handler] pipeline including trace handler according to Config.
func BuildHandler(cfg *config.Config, out io.Writer, customReplaceAttr ReplaceAttrFunc) slog.Handler {
	if config.IsGCPStructuredLoggingEnabled(cfg) {
		return buildGCPHandler(cfg, out, customReplaceAttr)
	}

	base := BuildBaseHandler(cfg, out, customReplaceAttr)
	if isTraceCorrelationDisabled(cfg) {
		return base
	}

	return NewTraceHandler(base)
}

// resolveBaseFormat uses text output when the configuration is nil or its format is invalid.
func resolveBaseFormat(cfg *config.Config) config.Format {
	if cfg == nil {
		return config.FormatText
	}

	f, err := cfg.ParsedFormat()
	if err != nil {
		return config.FormatText
	}

	return f
}

// isTraceCorrelationDisabled treats a nil configuration as enabling trace correlation.
func isTraceCorrelationDisabled(cfg *config.Config) bool {
	return cfg != nil && cfg.DisableTraceCorrelation
}

// buildGCPHandler builds the GCP handler, using stdout when no output writer is supplied.
func buildGCPHandler(cfg *config.Config, out io.Writer, customReplaceAttr ReplaceAttrFunc) slog.Handler {
	targetOut := out
	if targetOut == nil {
		targetOut = os.Stdout
	}

	opts := BuildHandlerOptions(cfg, customReplaceAttr)

	return NewGCPHandler(targetOut, opts)
}
