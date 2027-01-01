/* This is the text that must appear at the top of source files. */

package core

type (
	// HttpRequest defines Google Cloud Logging HTTP request payload schema.
	HttpRequest struct {
		// RequestURL is the request URL, including its query string when available.
		RequestURL string `json:"requestUrl,omitempty"`
		// RequestMethod is the HTTP method used for the request.
		RequestMethod string `json:"requestMethod,omitempty"`
		// Latency holds the request duration; normalized log output uses seconds with an s suffix.
		Latency string `json:"latency,omitempty"`
		// UserAgent identifies the client software that made the request.
		UserAgent string `json:"userAgent,omitempty"`
		// RemoteIP identifies the client address.
		RemoteIP string `json:"remoteIp,omitempty"`
		// Protocol is the protocol used for the request.
		Protocol string `json:"protocol,omitempty"`
		// ResponseSize is the size of the response in bytes.
		ResponseSize int64 `json:"responseSize,omitempty"`
		// Status is the HTTP response status code.
		Status int `json:"status,omitempty"`
	}
)

const (
	// The bitSize64 selects 64-bit parsing for numeric HTTP fields.
	bitSize64 = 64
	// The durationSuffix denotes seconds in the formatted GCP latency.
	durationSuffix = "s"
)

// hasCoreFields reports whether the URL, method, or status is set.
func (r *HttpRequest) hasCoreFields() bool {
	return r.RequestURL != "" || r.RequestMethod != "" || r.Status != 0
}

// hasClientFields reports whether the user agent or remote IP is set.
func (r *HttpRequest) hasClientFields() bool {
	return r.UserAgent != "" || r.RemoteIP != ""
}

// hasNetworkFields reports whether the latency or protocol is set.
func (r *HttpRequest) hasNetworkFields() bool {
	return r.Latency != "" || r.Protocol != ""
}

// hasAuxFields reports whether any client or network field is set.
func (r *HttpRequest) hasAuxFields() bool {
	return r.hasClientFields() || r.hasNetworkFields()
}

// hasAnyFields reports whether a non-nil request contains any nonzero field.
func (r *HttpRequest) hasAnyFields() bool {
	if r.ResponseSize != 0 {
		return true
	}

	return r.hasCoreFields() || r.hasAuxFields()
}

// IsEmpty reports whether all fields of HttpRequest are unset.
func (r *HttpRequest) IsEmpty() bool {
	if r == nil {
		return true
	}

	return !r.hasAnyFields()
}
