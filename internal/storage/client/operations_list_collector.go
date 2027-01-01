// This is the text that must appear at the top of source files.

package client

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// listCollector accumulates objects and prefixes under a shared limit.
	listCollector struct {
		objects  []contracts.ObjectSummary
		prefixes []string
		limit    int32
	}

	// listRun holds the paginator and accumulated results for one listing.
	listRun struct {
		client    *Client
		pager     *s3.ListObjectsV2Paginator
		collector listCollector
	}
)

// full reports whether the requested combined result limit has been reached.
func (c *listCollector) full() bool {
	return c.limit > 0 && len(c.objects)+len(c.prefixes) >= int(c.limit)
}

// addObjects converts objects until the shared limit is reached.
func (c *listCollector) addObjects(items []types.Object) {
	for i := range items {
		if c.full() {
			return
		}

		item := &items[i]

		c.objects = append(c.objects, contracts.ObjectSummary{
			Key:          aws.ToString(item.Key),
			Size:         aws.ToInt64(item.Size),
			ETag:         aws.ToString(item.ETag),
			LastModified: aws.ToTime(item.LastModified),
		})
	}
}

// addPrefixes adds common prefixes until the shared limit is reached.
func (c *listCollector) addPrefixes(items []types.CommonPrefix) {
	for _, item := range items {
		if c.full() {
			return
		}

		c.prefixes = append(c.prefixes, aws.ToString(item.Prefix))
	}
}

// collectPage records a page and reports whether the requested limit has been reached.
func (c *listCollector) collectPage(page *s3.ListObjectsV2Output) bool {
	c.addObjects(page.Contents)
	c.addPrefixes(page.CommonPrefixes)

	return c.full()
}

// output packages the collected entries for the caller.
func (c *listCollector) output() *contracts.ListObjectsOutput {
	return &contracts.ListObjectsOutput{Objects: c.objects, Prefixes: c.prefixes}
}

// nextPage requests and collects a single page with its own timeout.
func (r *listRun) nextPage(ctx context.Context) (bool, error) {
	pageCtx, cancel := r.client.requestContext(ctx)
	defer cancel()

	page, err := r.pager.NextPage(pageCtx)
	if err != nil {
		return false, err
	}

	return r.collector.collectPage(page), nil
}

// shouldStop reports whether a listing limit or request error ended pagination.
func shouldStop(stop bool, err error) bool {
	return stop || err != nil
}

// drain collects pages until the paginator or the combined result limit is exhausted.
func (r *listRun) drain(ctx context.Context) error {
	if !r.pager.HasMorePages() {
		return nil
	}

	stop, err := r.nextPage(ctx)
	if shouldStop(stop, err) {
		return err
	}

	return r.drain(ctx)
}
