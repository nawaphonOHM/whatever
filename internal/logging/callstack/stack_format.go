/*
This is the text that must appear at the top of source files.
*/

package callstack

import (
	"fmt"
	"runtime"
	"strings"
	"time"
)

// writeBuilderString appends a string to the builder.
func writeBuilderString(sb *strings.Builder, s string) {
	_, err := sb.WriteString(s)
	if err != nil {
		return
	}
}

// formatSingleFrame writes a non-nil frame with its index.
func formatSingleFrame(sb *strings.Builder, i int, frame *Frame) {
	if frame == nil {
		return
	}

	pkg := frame.Package
	if pkg != "" {
		pkg += "."
	}

	line := fmt.Sprintf("  [%d] %s%s\n      at %s:%d\n      time: %s\n",
		i, pkg, frame.Function, frame.File, frame.Line, frame.Timestamp.Format(time.RFC3339Nano))
	writeBuilderString(sb, line)
}

// String returns a formatted multiline representation of the entire call stack.
func (cs *CallStack) String() string {
	if cs == nil {
		return "<nil stack>"
	}

	cs.mu.RLock()
	defer cs.mu.RUnlock()

	if len(cs.frames) == 0 {
		return "<empty stack>"
	}

	return formatFrames(cs.frames)
}

// formatFrames formats a sequence of frames.
func formatFrames(frames []*Frame) string {
	var sb strings.Builder

	writeBuilderString(&sb, "CallStack:\n")

	for i, f := range frames {
		formatSingleFrame(&sb, i, f)
	}

	return sb.String()
}

// applyFuncInfo fills in the package and, if missing, function name.
func applyFuncInfo(fn *runtime.Func, frame *Frame) {
	pkg, fnName := splitPackageAndFunc(fn.Name())

	frame.Package = pkg
	if frame.Function == "" {
		frame.Function = fnName
	}
}

// resolveCallerInfo looks up function information for a program counter.
func resolveCallerInfo(pc uintptr, frame *Frame) {
	if frame == nil {
		return
	}

	if fn := runtime.FuncForPC(pc); fn != nil {
		applyFuncInfo(fn, frame)
	}
}

// captureCallerFrame captures the named caller of a decorator.
func captureCallerFrame(name string) *Frame {
	const callerDepth = 2

	frame := &Frame{
		Function:  name,
		Timestamp: time.Now(),
	}
	// Capture the caller's location separately from the decorated function name.
	pc, file, line, ok := runtime.Caller(callerDepth)
	if ok {
		frame.File = file
		frame.Line = line
		resolveCallerInfo(pc, frame)
	}

	return frame
}

// splitPackageAndFunc separates a runtime function name into package and function.
func splitPackageAndFunc(fullName string) (pkg, function string) {
	lastSlash := strings.LastIndex(fullName, "/")

	prefix := ""
	rest := fullName

	if lastSlash >= 0 {
		prefix = fullName[:lastSlash+1]
		rest = fullName[lastSlash+1:]
	}

	firstDot := strings.Index(rest, ".")
	// The first dot after the last slash separates the package from the function.
	if firstDot >= 0 {
		return prefix + rest[:firstDot], rest[firstDot+1:]
	}

	// Without a dot, the entire final path component is the function name.
	return prefix, rest
}
