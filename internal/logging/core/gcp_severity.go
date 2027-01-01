/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"log/slog"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
)

// Google Cloud Logging standard severity level constants.
const (
	GCPSeverityDefault   = "DEFAULT"
	GCPSeverityDebug     = "DEBUG"
	GCPSeverityInfo      = "INFO"
	GCPSeverityNotice    = "NOTICE"
	GCPSeverityWarning   = "WARNING"
	GCPSeverityError     = "ERROR"
	GCPSeverityCritical  = "CRITICAL"
	GCPSeverityAlert     = "ALERT"
	GCPSeverityEmergency = "EMERGENCY"
)

// SeverityFromLevel maps a [slog.Level] to its standard GCP severity string.
func SeverityFromLevel(level slog.Level) string {
	if level < config.SlogLevelInfo {
		return GCPSeverityDebug
	}

	if level < config.SlogLevelWarn {
		return GCPSeverityInfo
	}

	return mapUpperSeverity(level)
}

// ParseGCPSeverity maps a string representation to its standard GCP severity string.
func ParseGCPSeverity(s string) string {
	norm := strings.ToLower(strings.TrimSpace(s))
	if norm == "" {
		return GCPSeverityDefault
	}

	if sev, ok := matchSpecialSeverity(norm); ok {
		return sev
	}

	return parseStandardSeverity(norm)
}

// mapUpperSeverity maps warning and higher levels to GCP severities.
func mapUpperSeverity(l slog.Level) string {
	if l < config.SlogLevelError {
		return GCPSeverityWarning
	}

	if l < config.SlogLevelFatal {
		return GCPSeverityError
	}

	return GCPSeverityCritical
}

// matchAlertEmergency recognizes alert and emergency severity names.
func matchAlertEmergency(s string) (string, bool) {
	switch s {
	case "alert":
		return GCPSeverityAlert, true
	case "emergency", "emerg":
		return GCPSeverityEmergency, true
	}

	return "", false
}

// matchSpecialSeverity recognizes GCP-specific severity names.
func matchSpecialSeverity(s string) (string, bool) {
	if s == "notice" {
		return GCPSeverityNotice, true
	}

	return matchAlertEmergency(s)
}

// parseStandardSeverity maps a normalized standard level or returns the default.
func parseStandardSeverity(norm string) string {
	lvl, err := config.ParseSlogLevel(norm)
	if err != nil {
		return GCPSeverityDefault
	}

	return SeverityFromLevel(lvl)
}
