package out_test

import (
	"errors"
	"io"
	"testing"

	"example.com/flushorder/internal/out"
)

// TestFinishFlushBeforeClose locks in the close/flush ordering: Finish must
// flush while the Flusher is still open, then close. The previous
// implementation closed first, so Flush short-circuited with
// io.ErrClosedPipe and never ran.
func TestFinishFlushBeforeClose(t *testing.T) {
	f := &out.Flusher{}
	if _, err := f.Write([]byte("payload")); err != nil {
		t.Fatalf("write: %v", err)
	}

	// Finish must succeed: the flush ran while the Flusher was open.
	if err := out.Finish(f); err != nil {
		t.Fatalf("finish: %v", err)
	}

	// Regression guard: the bug's signature was Finish returning
	// io.ErrClosedPipe because it flushed after closing.
	if err := out.Finish(f); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("second finish: want io.ErrClosedPipe, got %v", err)
	}

	// After Finish the Flusher must be closed: Flush now refuses.
	if err := f.Flush(); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("post-finish flush: want io.ErrClosedPipe, got %v", err)
	}
}
