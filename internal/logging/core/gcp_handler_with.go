/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"log/slog"
)

// flushTopAttrs moves pending top-level attributes into the payload before entering a group.
func flushTopAttrs(payload map[string]any, topAttrs []slog.Attr, groups []string) {
	if len(topAttrs) == 0 || len(groups) > 0 {
		return
	}

	addAttrsToMap(payload, nil, topAttrs, nil)
}

// WithGroup returns a new GCPHandler with the specified group added.
func (gh *GCPHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return gh
	}

	newPayload := cloneMap(gh.payload)
	flushTopAttrs(newPayload, gh.topAttrs, gh.groups)

	return &GCPHandler{
		out:     gh.out,
		mu:      gh.mu,
		opts:    gh.opts,
		groups:  cloneGroups(gh.groups, name),
		payload: newPayload,
	}
}

// withUngroupedAttrs stores replaced top-level attributes for later HTTP metadata extraction.
func (gh *GCPHandler) withUngroupedAttrs(attrs []slog.Attr) slog.Handler {
	replaced := replaceAttrsList(nil, attrs, gh.opts.ReplaceAttr)
	newTop := make([]slog.Attr, 0, len(gh.topAttrs)+len(replaced))

	newTop = append(newTop, gh.topAttrs...)
	newTop = append(newTop, replaced...)

	return &GCPHandler{
		out:      gh.out,
		mu:       gh.mu,
		opts:     gh.opts,
		groups:   gh.groups,
		payload:  cloneMap(gh.payload),
		topAttrs: newTop,
	}
}

// WithAttrs returns a new GCPHandler with the specified attributes added.
func (gh *GCPHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return gh
	}

	if len(gh.groups) == 0 {
		return gh.withUngroupedAttrs(attrs)
	}

	newPayload := cloneMap(gh.payload)
	addAttrsToMap(newPayload, gh.groups, attrs, gh.opts.ReplaceAttr)

	return &GCPHandler{
		out:      gh.out,
		mu:       gh.mu,
		opts:     gh.opts,
		groups:   gh.groups,
		payload:  newPayload,
		topAttrs: gh.topAttrs,
	}
}
