//go:build testcontainers

// This is the text that must appear at the top of source files.

package storage_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

const (
	// pagedListingObjectCount exceeds the S3 page size to exercise continuation tokens.
	pagedListingObjectCount = 1001
	// localStackListingWorkers bounds concurrent fixture uploads.
	localStackListingWorkers = 16
	// localStackDeleteBatchSize is the maximum number of keys in an S3 batch deletion.
	localStackDeleteBatchSize = 1000
)

func TestLocalStackListObjectsPaginates(t *testing.T) {
	requireSharedLocalStack(t)

	prefix := localStackObjectKey(t, "pages/")
	cleanupLocalStackPagedObjects(t, prefix, pagedListingObjectCount)
	putLocalStackPagedObjects(t, prefix, pagedListingObjectCount)

	listed, err := sharedStorage.ListObjects(t.Context(), storage.ListObjectsInput{Prefix: prefix})
	require.NoError(t, err)
	require.Len(t, listed.Objects, pagedListingObjectCount)
}

// putLocalStackPagedObjects uploads a deterministic set of keys concurrently.
func putLocalStackPagedObjects(t *testing.T, prefix string, count int) {
	t.Helper()

	jobs := make(chan int)
	errs := make(chan error, count)

	var workers sync.WaitGroup

	startLocalStackListingWorkers(&workers, prefix, jobs, errs)
	queueLocalStackListingJobs(jobs, count)
	waitLocalStackListingWorkers(t, &workers, errs)
}

// startLocalStackListingWorkers launches workers to upload paginated listing fixtures.
func startLocalStackListingWorkers(workers *sync.WaitGroup, prefix string, jobs <-chan int, errs chan<- error) {
	for range localStackListingWorkers {
		workers.Go(func() { putLocalStackPagedObjectsWorker(prefix, jobs, errs) })
	}
}

// queueLocalStackListingJobs sends each object index and closes the job channel.
func queueLocalStackListingJobs(jobs chan<- int, count int) {
	for index := range count {
		jobs <- index
	}

	close(jobs)
}

// waitLocalStackListingWorkers reports upload errors after all workers finish.
func waitLocalStackListingWorkers(t *testing.T, workers *sync.WaitGroup, errs chan error) {
	t.Helper()
	workers.Wait()
	close(errs)

	for err := range errs {
		require.NoError(t, err)
	}
}

// putLocalStackPagedObjectsWorker uploads jobs and sends failures to the caller.
func putLocalStackPagedObjectsWorker(prefix string, jobs <-chan int, errs chan<- error) {
	for index := range jobs {
		key := fmt.Sprintf("%s%04d", prefix, index)

		_, err := sharedStorage.PutObject(context.Background(), storage.PutObjectInput{
			Key: key, Body: strings.NewReader("pagination payload"),
		})
		if err != nil {
			errs <- fmt.Errorf("put paginated listing object %q: %w", key, err)
		}
	}
}

// cleanupLocalStackPagedObjects registers batched removal even if an upload fails.
func cleanupLocalStackPagedObjects(t *testing.T, prefix string, count int) {
	t.Helper()
	t.Cleanup(func() {
		for start := 0; start < count; start += localStackDeleteBatchSize {
			end := min(start+localStackDeleteBatchSize, count)
			deleteLocalStackPagedObjectBatch(t, prefix, start, end)
		}
	})
}

// deleteLocalStackPagedObjectBatch removes a half-open range of fixture keys.
func deleteLocalStackPagedObjectBatch(t *testing.T, prefix string, start, end int) {
	t.Helper()

	objects := make([]types.ObjectIdentifier, 0, end-start)
	for index := start; index < end; index++ {
		objects = append(objects, types.ObjectIdentifier{Key: aws.String(fmt.Sprintf("%s%04d", prefix, index))})
	}

	_, err := sharedStorage.RawClient().DeleteObjects(context.Background(), &s3.DeleteObjectsInput{
		Bucket: aws.String(sharedStorage.DefaultBucket()),
		Delete: &types.Delete{Objects: objects, Quiet: aws.Bool(true)},
	})
	if err != nil {
		t.Errorf("delete paginated listing objects %q: %v", prefix, err)
	}
}
