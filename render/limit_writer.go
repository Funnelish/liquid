package render

import (
	"fmt"
	"io"
)

// limitWriter passes writes on to w until limit bytes have gone through. The write that would pass the limit fails and
// writes nothing, and every write after it fails too, so one oversized output can't be followed by a smaller one.
type limitWriter struct {
	w      io.Writer
	left   int
	limit  int
	failed bool
}

func newLimitWriter(w io.Writer, limit int) io.Writer {
	if limit <= 0 {
		return w
	}

	return &limitWriter{w: w, left: limit, limit: limit}
}

// exceeded is the error of a writer that refused a write, and nil for any other writer.
func exceeded(w io.Writer) error {
	if lw, ok := w.(*limitWriter); ok && lw.failed {
		return lw.err()
	}

	return nil
}

func (lw *limitWriter) err() error {
	return fmt.Errorf("the output of this template is larger than %d bytes", lw.limit)
}

func (lw *limitWriter) Write(p []byte) (int, error) {
	if lw.failed || len(p) > lw.left {
		lw.failed = true

		return 0, lw.err()
	}

	lw.left -= len(p)

	return lw.w.Write(p)
}
