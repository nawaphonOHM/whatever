/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"log/slog"
	"time"
)

// resolveRecordTime omits zero timestamps and formats other times in UTC.
func resolveRecordTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}

	return t.UTC().Format(time.RFC3339Nano)
}

// enrichSource adds source metadata only when enabled and a PC is available.
func (gh *GCPHandler) enrichSource(payload map[string]any, pc uintptr) {
	if gh.opts.AddSource && pc != 0 {
		addSourceLocation(payload, pc)
	}
}

// replaceGroupAttr applies replacement recursively, inlining unnamed groups and dropping empty ones.
func replaceGroupAttr(groups []string, attr slog.Attr, replace ReplaceAttrFunc) []slog.Attr {
	val := attr.Value.Resolve()
	if attr.Key == "" {
		return replaceAttrsList(groups, val.Group(), replace)
	}

	subGroups := cloneGroups(groups, attr.Key)
	subReplaced := replaceAttrsList(subGroups, val.Group(), replace)
	if len(subReplaced) > 0 {
		return []slog.Attr{slog.Group(attr.Key, leftoversToAny(subReplaced)...)}
	}

	return nil
}

// appendReplacedAttr appends a replaced leaf or the surviving members of a group.
func appendReplacedAttr(res []slog.Attr, groups []string, a slog.Attr, replace ReplaceAttrFunc) []slog.Attr {
	val := a.Value.Resolve()
	if val.Kind() == slog.KindGroup {
		return append(res, replaceGroupAttr(groups, a, replace)...)
	}

	if attr, ok := applyReplace(groups, a, replace); ok {
		return append(res, attr)
	}

	return res
}

// replaceAttrsList applies replacement while preserving the order of surviving attributes.
func replaceAttrsList(groups []string, attrs []slog.Attr, replace ReplaceAttrFunc) []slog.Attr {
	res := make([]slog.Attr, 0, len(attrs))
	for i := range attrs {
		res = appendReplacedAttr(res, groups, attrs[i], replace)
	}

	return res
}

// mergeTopAttrs combines previously replaced handler attributes with replaced record attributes.
func mergeTopAttrs(stored []slog.Attr, record *slog.Record, replace ReplaceAttrFunc) []slog.Attr {
	rawAttrs := collectRecordAttrs(record)
	recordReplaced := replaceAttrsList(nil, rawAttrs, replace)
	allTop := make([]slog.Attr, 0, len(stored)+len(recordReplaced))

	allTop = append(allTop, stored...)
	allTop = append(allTop, recordReplaced...)

	return allTop
}

// processUngroupedAttrs extracts HTTP metadata when applicable and adds remaining attributes to the payload.
func (gh *GCPHandler) processUngroupedAttrs(record *slog.Record, payload map[string]any) *HttpRequest {
	allTop := mergeTopAttrs(gh.topAttrs, record, gh.opts.ReplaceAttr)
	isHTTP := isHTTPMessage(record.Message)
	if isHTTP || hasExplicitHTTPAttr(allTop) {
		httpReq, remaining := extractHTTPRequest(allTop, isHTTP)
		addAttrsToMap(payload, nil, remaining, nil)

		return httpReq
	}

	addAttrsToMap(payload, nil, allTop, nil)

	return nil
}

// processRecordAttrs applies the current group path and adds optional source metadata.
func (gh *GCPHandler) processRecordAttrs(record *slog.Record, payload map[string]any) *HttpRequest {
	var httpReq *HttpRequest

	if len(gh.groups) == 0 {
		httpReq = gh.processUngroupedAttrs(record, payload)
	} else {
		rawAttrs := collectRecordAttrs(record)
		addAttrsToMap(payload, gh.groups, rawAttrs, gh.opts.ReplaceAttr)
	}

	gh.enrichSource(payload, record.PC)

	return httpReq
}

// buildEntry assembles a record using a copy of the handler's stored payload.
func (gh *GCPHandler) buildEntry(record *slog.Record) GCPLogEntry {
	recordPayload := cloneMap(gh.payload)
	httpReq := gh.processRecordAttrs(record, recordPayload)

	return GCPLogEntry{
		HTTPRequest: httpReq,
		Payload:     recordPayload,
		Message:     ParseGCPMessage(record.Message),
		Timestamp:   resolveRecordTime(record.Time),
		Severity:    SeverityFromLevel(record.Level),
	}
}
