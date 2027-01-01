// This is the text that must appear at the top of source files.

package server

type (
	// HTTPFields defines HTTP routing and path handling options.
	HTTPFields struct {
		// Deprecated: CORSPath is retained for compatibility and no longer configures server CORS.
		CORSPath               string `env:"OHM9996_SERVER_CORS_PATH" envDefault:""`
		CORSYAML               string `env:"OHM9996_SERVER_CORS_YML_YAML" envDefault:""`
		CORSJSON               string `env:"OHM9996_SERVER_CORS_JSON" envDefault:""`
		RedirectTrailingSlash  bool   `env:"OHM9996_SERVER_REDIRECT_TRAILING_SLASH" envDefault:"true"`
		RedirectFixedPath      bool   `env:"OHM9996_SERVER_REDIRECT_FIXED_PATH" envDefault:"false"`
		HandleMethodNotAllowed bool   `env:"OHM9996_SERVER_HANDLE_METHOD_NOT_ALLOWED" envDefault:"true"`
		UseRawPath             bool   `env:"OHM9996_SERVER_USE_RAW_PATH" envDefault:"false"`
		UnescapePathValues     bool   `env:"OHM9996_SERVER_UNESCAPE_PATH_VALUES" envDefault:"true"`
		RemoveExtraSlash       bool   `env:"OHM9996_SERVER_REMOVE_EXTRA_SLASH" envDefault:"false"`
	}
)

// defaultHTTPFields returns the default routing and path handling options.
func defaultHTTPFields() HTTPFields {
	return HTTPFields{
		RedirectTrailingSlash:  true,
		RedirectFixedPath:      false,
		HandleMethodNotAllowed: true,
		UseRawPath:             false,
		UnescapePathValues:     true,
		RemoveExtraSlash:       false,
		CORSPath:               "",
		CORSYAML:               "",
		CORSJSON:               "",
	}
}
