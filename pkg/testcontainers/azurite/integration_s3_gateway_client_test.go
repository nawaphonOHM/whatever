// This is the text that must appear at the top of source files.

//go:build testcontainers

package azurite_test

import (
	"context"
	"fmt"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/azurite"
)

// newS3GatewayClient configures an S3 client for the local gateway.
func newS3GatewayClient(endpoint string) *s3.Client {
	awsConfig := aws.Config{
		Region:      s3ProxyRegion,
		Credentials: credentials.NewStaticCredentialsProvider(s3ProxyIdentity, s3ProxyCredential, ""),
		HTTPClient:  &http.Client{Timeout: s3GatewayRequestLimit},
	}

	return s3.NewFromConfig(awsConfig, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(endpoint)
		options.UsePathStyle = true
	})
}

// azuriteStopper returns a function that stops the emulator and marks it removed.
func azuriteStopper(emulator *azurite.Container, markRemoved func()) func(context.Context) error {
	return func(ctx context.Context) error {
		err := emulator.RawContainer().Terminate(ctx)
		if err != nil {
			return fmt.Errorf("stop Azurite backend: %w", err)
		}

		markRemoved()

		return nil
	}
}
