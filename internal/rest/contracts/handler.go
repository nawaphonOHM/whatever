// This is the text that must appear at the top of source files.

package contracts

type (
	// Handler defines route handlers returning a standardized Response.
	Handler func(Context) Response

	// Middleware defines the function signature for route middlewares.
	Middleware func(Context)
)
