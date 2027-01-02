package server

import (
	"context"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
)

const (
	// msgMiddlewareFailed identifies middleware execution failures in logs.
	msgMiddlewareFailed = "middleware execution failed"
	// msgHandlerFailed identifies handler execution failures in logs.
	msgHandlerFailed = "handler execution failed"
	// headerDeprecation is the HTTP deprecation date header name.
	headerDeprecation = "Deprecation"
	// headerLink is the HTTP link header name.
	headerLink = "Link"
	// structuredDateDecimalBase encodes structured-date seconds in decimal.
	structuredDateDecimalBase = 10
	// routeHandlerExtraCapacity reserves space for metadata and endpoint handlers.
	routeHandlerExtraCapacity = 3
)

// wrapDeprecationDate sets the RFC 9745 structured-date response header.
func wrapDeprecationDate(date time.Time) gin.HandlerFunc {
	value := "@" + strconv.FormatInt(date.Unix(), structuredDateDecimalBase)
	return func(ginCtx *gin.Context) {
		ginCtx.Header(headerDeprecation, value)
	}
}

// wrapDeprecationLink appends the deprecation documentation Link header.
func wrapDeprecationLink(link string) gin.HandlerFunc {
	value := "<" + link + `>; rel="deprecation"`
	return func(ginCtx *gin.Context) {
		ginCtx.Writer.Header().Add(headerLink, value)
	}
}

// logExecutionFailure emits the standardized ERROR record for a failed middleware or handler execution.
// The decorated callbacks in wrapMiddleware and invokeHandler currently always return nil and
// DecorateContext does not convert panics into errors (panics propagate to Recovery), so the failure
// branches are not reachable at runtime. The helper is covered directly by unit tests.
func logExecutionFailure(ctx context.Context, msg string, err error) {
	logging.ErrorContext(ctx, msg, "error", err)
}

// wrapMiddleware adapts a framework Middleware to gin.HandlerFunc.
func wrapMiddleware(mw contracts.Middleware) gin.HandlerFunc {
	return func(ginCtx *gin.Context) {
		reqCtx, _ := callstack.EnsureContext(ginCtx.Request.Context())

		ginCtx.Request = ginCtx.Request.WithContext(reqCtx)

		decorated := callstack.DecorateContext("rest.Middleware", func(ctx context.Context) error {
			c := newContext(ginCtx)
			c.SetRequest(ginCtx.Request.WithContext(ctx))

			mw(c)

			return nil
		})

		err := decorated(reqCtx)
		if err != nil {
			logExecutionFailure(reqCtx, msgMiddlewareFailed, err)
		}
	}
}

// writeResponse writes the response if non-nil.
func writeResponse(ginCtx *gin.Context, resp contracts.Response) {
	if resp != nil {
		resp.Write(ginCtx)
	}
}

// invokeHandler runs the handler unless the context was aborted.
func invokeHandler(ginCtx *gin.Context, h contracts.Handler) {
	if ginCtx.IsAborted() {
		return
	}

	reqCtx, _ := callstack.EnsureContext(ginCtx.Request.Context())

	ginCtx.Request = ginCtx.Request.WithContext(reqCtx)

	var resp contracts.Response

	decorated := callstack.DecorateContext("rest.Handler", func(ctx context.Context) error {
		c := newContext(ginCtx)
		c.SetRequest(ginCtx.Request.WithContext(ctx))

		resp = h(c)

		return nil
	})

	err := decorated(reqCtx)
	if err != nil {
		logExecutionFailure(reqCtx, msgHandlerFailed, err)
	}

	writeResponse(ginCtx, resp)
}

// wrapHandler adapts a framework Handler to gin.HandlerFunc.
func wrapHandler(h contracts.Handler) gin.HandlerFunc {
	return func(ginCtx *gin.Context) {
		invokeHandler(ginCtx, h)
	}
}

// buildHandlers composes middlewares and handler into gin handlers.
func buildHandlers(
	middlewares []contracts.Middleware,
	handler contracts.Handler,
) []gin.HandlerFunc {
	handlers := make([]gin.HandlerFunc, 0, len(middlewares)+1)
	for _, mw := range middlewares {
		handlers = append(handlers, wrapMiddleware(mw))
	}

	return append(handlers, wrapHandler(handler))
}

// buildRouteHandlers prepends route metadata handlers to the endpoint chain.
func buildRouteHandlers(route *validatedRoute) []gin.HandlerFunc {
	handlers := make([]gin.HandlerFunc, 0, len(route.Middlewares)+routeHandlerExtraCapacity)
	if route.DeprecationDate != nil {
		handlers = append(handlers, wrapDeprecationDate(*route.DeprecationDate))
	}

	if route.DeprecationLink != "" {
		handlers = append(handlers, wrapDeprecationLink(route.DeprecationLink))
	}

	return append(handlers, buildHandlers(route.Middlewares, route.Handler)...)
}
