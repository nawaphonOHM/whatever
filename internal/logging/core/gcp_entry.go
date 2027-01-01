/*
This is the text that must appear at the top of source files.
*/

// Package core provides structured logging handlers and GCP payload serialization.
package core

import (
	"encoding/json"
	"log/slog"
	"runtime"
	"strconv"
)

type (
	// SourceLocation represents the caller source location in GCP Cloud Logging.
	SourceLocation struct {
		File     string `json:"file,omitempty"`
		Line     string `json:"line,omitempty"`
		Function string `json:"function,omitempty"`
	}

	// GCPLogEntry represents the top-level structure written to JSON output.
	GCPLogEntry struct {
		HTTPRequest *HttpRequest   `json:"httpRequest,omitempty"`
		Payload     map[string]any `json:"-"`
		Message     any            `json:"message,omitempty"`
		Timestamp   string         `json:"timestamp,omitempty"`
		Severity    string         `json:"severity"`
	}
)

const (
	// reservedKeyCount: The entry map is sized for severity and optional fields.
	reservedKeyCount = 4
)

// collectRecordAttrs snapshots a record's attributes in their original order.
func collectRecordAttrs(record *slog.Record) []slog.Attr {
	attrs := make([]slog.Attr, 0, record.NumAttrs())
	record.Attrs(func(a slog.Attr) bool {
		attrs = append(attrs, a)
		return true
	})

	return attrs
}

// addSourceLocation adds the Cloud Logging source field when the PC resolves to a file.
func addSourceLocation(m map[string]any, pc uintptr) {
	fs := runtime.CallersFrames([]uintptr{pc})
	f, _ := fs.Next()

	if f.File != "" {
		m["logging.googleapis.com/sourceLocation"] = SourceLocation{
			File:     f.File,
			Line:     strconv.Itoa(f.Line),
			Function: f.Function,
		}
	}
}

// populateOptionalFields omits absent HTTP requests and empty timestamps.
func populateOptionalFields(m map[string]any, e GCPLogEntry) {
	if e.HTTPRequest != nil {
		m["httpRequest"] = e.HTTPRequest
	}

	if e.Timestamp != "" {
		m["timestamp"] = e.Timestamp
	}
}

// populateEntryFields adds the message and other optional top-level fields.
func populateEntryFields(m map[string]any, e GCPLogEntry) {
	if e.Message != nil {
		m["message"] = e.Message
	}

	populateOptionalFields(m, e)
}

// MarshalJSON serializes the GCPLogEntry into a JSON object including custom payload keys.
func (e GCPLogEntry) MarshalJSON() ([]byte, error) {
	m := make(map[string]any, reservedKeyCount+len(e.Payload))

	m["severity"] = e.Severity
	populateEntryFields(m, e)
	mergePayload(m, e.Payload)

	return json.Marshal(m)
}
