/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"io"
	"os"
)

// isStandardIO treats a nil writer, stdout, and stderr as standard output targets.
func isStandardIO(w io.Writer) bool {
	return w == nil || w == os.Stdout || w == os.Stderr
}

// isDiscardOrStdin identifies streams that a logger should not close.
func isDiscardOrStdin(w io.Writer) bool {
	return w == os.Stdin || w == io.Discard
}

// isSpecialStream identifies streams that should not be owned or closed by a logger.
func isSpecialStream(w io.Writer) bool {
	if isStandardIO(w) {
		return true
	}

	return isDiscardOrStdin(w)
}

// isCloserStream returns the writer's closer only when the stream is not special.
func isCloserStream(w io.Writer) io.Closer {
	if isSpecialStream(w) {
		return nil
	}

	if c, ok := w.(io.Closer); ok {
		return c
	}

	return nil
}
