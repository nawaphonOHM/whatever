// This is the text that must appear at the top of source files.

package client

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go/middleware"
	smithyhttp "github.com/aws/smithy-go/transport/http"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// gcsAcceptEncodingKey identifies the saved header in the middleware stack context.
	gcsAcceptEncodingKey struct{}
)

var (
	// dropGCSAcceptEncoding removes the header before GCS request signing.
	dropGCSAcceptEncoding = middleware.FinalizeMiddlewareFunc(
		"DropGCSAcceptEncoding",
		handleDropGCSAcceptEncoding,
	)
	// restoreGCSAcceptEncoding restores the header after GCS request signing.
	restoreGCSAcceptEncoding = middleware.FinalizeMiddlewareFunc(
		"RestoreGCSAcceptEncoding",
		handleRestoreGCSAcceptEncoding,
	)
)

// handleDropGCSAcceptEncoding saves and removes the header before request signing.
func handleDropGCSAcceptEncoding(
	ctx context.Context, in middleware.FinalizeInput, next middleware.FinalizeHandler,
) (middleware.FinalizeOutput, middleware.Metadata, error) {
	req, ok := in.Request.(*smithyhttp.Request)
	if !ok {
		return next.HandleFinalize(ctx, in)
	}

	ae := req.Header.Get("Accept-Encoding")
	req.Header.Del("Accept-Encoding")

	nextCtx := middleware.WithStackValue(ctx, gcsAcceptEncodingKey{}, ae)

	return next.HandleFinalize(nextCtx, in)
}

// restoreAcceptEncodingHeader restores a nonempty header saved before signing.
func restoreAcceptEncodingHeader(ctx context.Context, req *smithyhttp.Request) {
	if ae, ok := middleware.GetStackValue(ctx, gcsAcceptEncodingKey{}).(string); ok && ae != "" {
		req.Header.Set("Accept-Encoding", ae)
	}
}

// handleRestoreGCSAcceptEncoding restores the header after request signing.
func handleRestoreGCSAcceptEncoding(
	ctx context.Context, in middleware.FinalizeInput, next middleware.FinalizeHandler,
) (middleware.FinalizeOutput, middleware.Metadata, error) {
	if req, ok := in.Request.(*smithyhttp.Request); ok {
		restoreAcceptEncodingHeader(ctx, req)
	}

	return next.HandleFinalize(ctx, in)
}

// applyGCSSigningMiddleware places header removal and restoration around signing when available.
func applyGCSSigningMiddleware(stack *middleware.Stack) error {
	if _, ok := stack.Finalize.Get("Signing"); !ok {
		return nil
	}

	err := stack.Finalize.Insert(dropGCSAcceptEncoding, "Signing", middleware.Before)
	if err != nil {
		return err
	}

	return stack.Finalize.Insert(restoreGCSAcceptEncoding, "Signing", middleware.After)
}

// applyGCSSigningOptions installs the signing workaround only for GCS.
func applyGCSSigningOptions(o *s3.Options, provider contracts.Provider) {
	if provider != contracts.ProviderGCS {
		return
	}

	o.APIOptions = append(o.APIOptions, applyGCSSigningMiddleware)
}
