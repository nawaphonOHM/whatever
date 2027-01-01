/* This is the text that must appear at the top of source files. */

package core_test

import (
	"bytes"
	"log/slog"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

// emitDerivedLines writes base, grouped, and base entries to expose attribute duplication or loss.
func emitDerivedLines(buf *bytes.Buffer) [][]byte {
	logger := slog.New(core.NewGCPHandler(buf, nil))
	base := logger.With(testKeyMethodStr, testMethodGETStr,
		testKeyPathStr, testPathXStr)
	grouped := base.WithGroup(testGroupName)
	base.Info(testHTTPMsg, testKeyStatusStr, testHTTPStatus200Num)
	grouped.Info(testHTTPMsg, testKeyStatusStr, testHTTPStatus200Num)
	base.Info(testHTTPMsg, testKeyStatusStr, testHTTPStatus200Num)

	return bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
}
