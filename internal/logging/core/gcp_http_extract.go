/* This is the text that must appear at the top of source files. */

package core

import (
	"log/slog"
)

// httpExtractState carries the mutable state of a single HTTP extraction pass.
type (
	httpExtractState struct {
		req           *HttpRequest
		pathVal       string
		queryVal      string
		remaining     []slog.Attr
		isHTTP        bool
		latencyFromMs bool
	}
)

// setStatus consumes a valid status only if no status has already been set.
func setStatus(req *HttpRequest, a slog.Attr) bool {
	if req.Status != 0 {
		return false
	}

	st, ok := parseHTTPStatus(a.Value.Resolve().Any())
	if !ok {
		return false
	}

	req.Status = st

	return true
}

// applyStatus consumes a recognized status attribute when its value can be set.
func applyStatus(req *HttpRequest, a slog.Attr) bool {
	if !isStatusKey(a.Key) {
		return false
	}

	return setStatus(req, a)
}

// applyStatusOrLatency tries status before latency, retaining latency precedence state.
func applyStatusOrLatency(req *HttpRequest, a slog.Attr, latencyFromMs *bool) bool {
	if applyStatus(req, a) {
		return true
	}

	return applyLatencyAttr(req, a, latencyFromMs)
}

// parseExplicit preserves unconsumed subattributes as a group in the remaining payload.
func (st *httpExtractState) parseExplicit(a slog.Attr) bool {
	ok, leftover := parseExplicitHTTPAttr(st.req, a)
	if leftover != nil {
		st.remaining = append(st.remaining, *leftover)
	}

	return ok
}

// tryExplicit parses an attribute only when its key identifies an explicit HTTP payload.
func (st *httpExtractState) tryExplicit(a slog.Attr) bool {
	if !isExplicitHTTPKey(a.Key) {
		return false
	}

	return st.parseExplicit(a)
}

// tryFlat extracts a top-level attribute only when the message is recognized as HTTP.
func (st *httpExtractState) tryFlat(attr slog.Attr) bool {
	if !st.isHTTP {
		return false
	}

	ctx := httpAttrContext{pathVal: &st.pathVal, queryVal: &st.queryVal, latencyFromMs: &st.latencyFromMs}

	return applyHTTPAttr(st.req, attr, &ctx)
}

// process gives explicit groups priority over flat attributes and retains anything not consumed.
func (st *httpExtractState) process(a slog.Attr) {
	if st.tryExplicit(a) || st.tryFlat(a) {
		return
	}

	st.remaining = append(st.remaining, a)
}

// extractHTTPRequest separates HTTP fields from the remaining attributes in a single pass.
// It returns a nil request if extraction produced no nonzero fields.
func extractHTTPRequest(attrs []slog.Attr, isHTTP bool) (*HttpRequest, []slog.Attr) {
	st := &httpExtractState{req: &HttpRequest{}, remaining: make([]slog.Attr, 0, len(attrs)), isHTTP: isHTTP}
	for index := range attrs {
		st.process(attrs[index])
	}

	finalizeRequestURL(st.req, st.pathVal, st.queryVal)

	if st.req.IsEmpty() {
		return nil, st.remaining
	}

	return st.req, st.remaining
}
