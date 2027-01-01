// This is the text that must appear at the top of source files.

package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// getResult holds the request and its header timeout until ownership is resolved.
	getResult struct {
		out    *s3.GetObjectOutput
		err    error
		cancel context.CancelCauseFunc
		guard  *time.Timer
	}

	// cancelOnClose releases the request context when the caller closes the response body.
	cancelOnClose struct {
		io.ReadCloser
		cancel context.CancelCauseFunc
	}
)

// Close closes the response body and releases its request context.
func (b *cancelOnClose) Close() error {
	err := b.ReadCloser.Close()
	b.cancel(nil)

	return err
}

// startHeaderTimer cancels the request with [context.DeadlineExceeded] if headers do not arrive in d.
func startHeaderTimer(d time.Duration, cancel context.CancelCauseFunc) *time.Timer {
	if d <= 0 {
		return nil
	}

	return time.AfterFunc(d, func() { cancel(context.DeadlineExceeded) })
}

// stopHeaderTimer reports whether the header deadline was avoided.
func stopHeaderTimer(t *time.Timer) bool {
	return t == nil || t.Stop()
}

// closeBody closes a response body when one was returned.
func closeBody(out *s3.GetObjectOutput) error {
	if out == nil || out.Body == nil {
		return nil
	}

	return out.Body.Close()
}

// timeoutError preserves both the header deadline and any underlying request error.
func timeoutError(err error) error {
	if err == nil {
		return fmt.Errorf("get object: %w", context.DeadlineExceeded)
	}

	return fmt.Errorf("get object: %w: %w", context.DeadlineExceeded, err)
}

// failure returns the mapped error for a failed or timed-out request, or nil on success.
func (r getResult) failure() error {
	if !stopHeaderTimer(r.guard) {
		return timeoutError(r.err)
	}

	if r.err != nil {
		return mapError(r.err)
	}

	return nil
}

// release closes a discarded response body and the request context.
func (r getResult) release() error {
	err := closeBody(r.out)
	r.cancel(nil)

	return err
}

// finishGet releases failed requests or transfers body ownership to the caller.
func finishGet(r getResult) (*contracts.GetObjectOutput, error) {
	err := r.failure()
	if err != nil {
		return nil, errors.Join(err, r.release())
	}

	res := mapGetObjectOutput(r.out)

	res.Body = &cancelOnClose{ReadCloser: r.out.Body, cancel: r.cancel}

	return res, nil
}
