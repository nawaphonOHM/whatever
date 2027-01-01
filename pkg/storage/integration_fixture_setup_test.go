//go:build testcontainers

// This is the text that must appear at the top of source files.

package storage_test

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/testcontainers/testcontainers-go/modules/localstack"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

const (
	// localStackImage pins the container version used by integration tests.
	localStackImage = "localstack/localstack:4.14.0"
	// localStackPort is the S3-compatible endpoint exposed by the container.
	localStackPort = "4566/tcp"
	// localStackBucket is provisioned before the shared client is connected.
	localStackBucket = "whatever-integration-bucket"
)

var (
	// errNoLocalStackContainer reports an unexpected nil container from the fixture runner.
	errNoLocalStackContainer = errors.New("start LocalStack container: no container returned")
)

// setupSharedLocalStack starts the fixture and initializes the shared storage client.
func setupSharedLocalStack() error {
	ctx := context.Background()

	container, err := startLocalStackContainer(ctx)
	if err != nil {
		return err
	}

	sharedLocalStack = container

	return connectSharedStorage(ctx, container)
}

// startLocalStackContainer also registers cleanup for partially started containers.
func startLocalStackContainer(ctx context.Context) (*localstack.LocalStackContainer, error) {
	container, err := localstack.Run(ctx, localStackImage)
	registerLocalStackCleanup(container)

	if err != nil {
		return nil, fmt.Errorf("start LocalStack container: %w", err)
	}

	if container == nil {
		return nil, errNoLocalStackContainer
	}

	return container, nil
}

// registerLocalStackCleanup retains the termination function when a container exists.
func registerLocalStackCleanup(container *localstack.LocalStackContainer) {
	if container != nil {
		sharedStorageCleanup = localStackCleanup(container)
	}
}

// localStackCleanup terminates the fixture with a context independent of any test.
func localStackCleanup(container *localstack.LocalStackContainer) func() {
	return func() {
		err := container.Terminate(context.Background())
		if err != nil {
			log.Printf("failed to terminate LocalStack container: %v", err)
		}
	}
}

// connectSharedStorage bootstraps the bucket before enabling the startup probe.
func connectSharedStorage(ctx context.Context, container *localstack.LocalStackContainer) error {
	cfg, err := localStackStorageConfig(ctx, container)
	if err != nil {
		return err
	}

	err = bootstrapLocalStackBucket(ctx, cfg)
	if err != nil {
		return err
	}

	return connectProbedSharedStorage(ctx, cfg)
}

// connectProbedSharedStorage initializes the shared client with its probe enabled.
func connectProbedSharedStorage(ctx context.Context, cfg *storage.Config) error {
	var err error

	sharedStorage, err = storage.ConnectWithConfig(ctx, cfg)
	if err != nil {
		return fmt.Errorf("connect storage client with startup probe: %w", err)
	}

	return nil
}

// bootstrapLocalStackBucket creates the bucket before the probed client is connected.
func bootstrapLocalStackBucket(ctx context.Context, cfg *storage.Config) error {
	client, err := storage.ConnectWithConfig(ctx, cfg, storage.WithSkipProbe(true))
	if err != nil {
		return fmt.Errorf("connect storage client for bucket bootstrap: %w", err)
	}

	_, err = client.RawClient().CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(localStackBucket)})
	if err != nil {
		return fmt.Errorf("create LocalStack test bucket: %w", err)
	}

	return nil
}
