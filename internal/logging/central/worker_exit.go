package central

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
)

var (
	// defaultWorker publishes the package singleton to concurrent callers.
	defaultWorker atomic.Pointer[Worker]
	// initWorkerOnce initializes the default worker at most once on demand.
	initWorkerOnce sync.Once
)

// Exit dispatches an exit event to the worker and flushes.
func (w *Worker) Exit(ctx context.Context, msg string, flag ExitFlag, args ...any) {
	w.EnqueueContext(ctx, newExitEvent(msg, flag, args...))
	w.Flush()
}

// DefaultWorker returns the package-level default worker.
func DefaultWorker() *Worker {
	if w := defaultWorker.Load(); w != nil {
		return w
	}

	initWorkerOnce.Do(func() {
		w := initDefaultWorker()
		defaultWorker.Store(w)
	})

	return defaultWorker.Load()
}

// SetDefaultWorker sets the package-level default worker.
func SetDefaultWorker(w *Worker) {
	if w != nil {
		defaultWorker.Store(w)
	}
}

// ResetDefaultLogger clears any explicit logger on the default central worker,
// restoring dynamic delegation to [slog.Default].
func ResetDefaultLogger() {
	DefaultWorker().ResetLogger()
}

// Dispatch enqueues an event to the default central worker.
func Dispatch(event *LogEvent) bool {
	return DispatchContext(context.Background(), event)
}

// DispatchContext enqueues an event with its processing context on the default worker.
func DispatchContext(ctx context.Context, event *LogEvent) bool {
	// False positive: this wrapper borrows the singleton worker;
	// proof: TestDefaultWorker_SingletonResourceProof in worker_singleton_proof_test.go.
	return DefaultWorker().EnqueueContext(ctx, event)
}

// FlushDefault flushes all events in the default worker.
func FlushDefault() {
	// False positive: this wrapper borrows the singleton worker;
	// proof: TestDefaultWorker_SingletonResourceProof in worker_singleton_proof_test.go.
	DefaultWorker().Flush()
}

// Exit dispatches an exit event to the default central worker.
func Exit(ctx context.Context, msg string, flag ExitFlag, args ...any) {
	// False positive: this wrapper borrows the singleton worker;
	// proof: TestDefaultWorker_SingletonResourceProof in worker_singleton_proof_test.go.
	DefaultWorker().Exit(ctx, msg, flag, args...)
}

// ExitWithGraceful dispatches a graceful exit event to the default central worker.
func ExitWithGraceful(ctx context.Context, msg string) {
	// False positive: this wrapper borrows the singleton worker;
	// proof: TestDefaultWorker_SingletonResourceProof in worker_singleton_proof_test.go.
	DefaultWorker().Exit(ctx, msg, ExitGraceful, nil, nil)
}

// ExitWithAbnormal dispatches an abnormal exit event to the default central worker.
func ExitWithAbnormal(ctx context.Context, msg string, err error, stack *callstack.CallStack) {
	// False positive: this wrapper borrows the singleton worker;
	// proof: TestDefaultWorker_SingletonResourceProof in worker_singleton_proof_test.go.
	DefaultWorker().Exit(ctx, msg, ExitAbnormal, err, stack)
}

// newExitEvent builds an exit event from the optional error and stack arguments.
func newExitEvent(msg string, flag ExitFlag, args ...any) *LogEvent {
	stack, err := parseExitArgs(args)

	return &LogEvent{
		Message:   msg,
		Level:     exitLevel(flag),
		Err:       err,
		ExitFlag:  flag,
		Stack:     stack,
		Timestamp: time.Now(),
	}
}

// parseExitArgs extracts the last error and stack independently, ignoring other arguments.
func parseExitArgs(args []any) (*callstack.CallStack, error) {
	var (
		err   error
		stack *callstack.CallStack
	)

	for _, arg := range args {
		stack, err = parseExitArg(arg, stack, err)
	}

	return stack, err
}

// parseExitArg replaces the matching payload and retains the other one.
func parseExitArg(arg any, stack *callstack.CallStack, err error) (*callstack.CallStack, error) {
	if value, ok := arg.(error); ok {
		return stack, value
	}

	if value, ok := arg.(*callstack.CallStack); ok {
		return value, err
	}

	return stack, err
}

// exitLevel uses error level for abnormal exits and info for all other flags.
func exitLevel(flag ExitFlag) slog.Level {
	if flag == ExitAbnormal {
		return slog.LevelError
	}

	return slog.LevelInfo
}

// initDefaultWorker creates and starts the asynchronous package worker.
func initDefaultWorker() *Worker {
	w := New(nil, DefaultBufferSize, os.Exit)
	w.Start()

	return w
}
