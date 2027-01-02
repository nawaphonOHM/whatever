package server

// HTTPFields defines HTTP routing and path handling options.
type HTTPFields struct {
	// Deprecated: CORSPath is retained for compatibility and no longer configures server CORS.
	CORSPath               string `env:"CORS_PATH" envDefault:""`
	CORSYAML               string `env:"-"`
	CORSJSON               string `env:"CORS_JSON" envDefault:""`
	RedirectTrailingSlash  bool   `env:"REDIRECT_TRAILING_SLASH" envDefault:"true"`
	RedirectFixedPath      bool   `env:"REDIRECT_FIXED_PATH" envDefault:"false"`
	HandleMethodNotAllowed bool   `env:"HANDLE_METHOD_NOT_ALLOWED" envDefault:"true"`
	UseRawPath             bool   `env:"USE_RAW_PATH" envDefault:"false"`
	UnescapePathValues     bool   `env:"UNESCAPE_PATH_VALUES" envDefault:"true"`
	RemoveExtraSlash       bool   `env:"REMOVE_EXTRA_SLASH" envDefault:"false"`
}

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
