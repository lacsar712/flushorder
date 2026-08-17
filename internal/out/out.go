package out

import (
	"bytes"
	"io"
)

type Flusher struct {
	buf bytes.Buffer
	closed bool
}

func (f *Flusher) Write(p []byte) (int, error) { return f.buf.Write(p) }
func (f *Flusher) Flush() error {
	if f.closed {
		return io.ErrClosedPipe
	}
	return nil
}
func (f *Flusher) Close() error { f.closed = true; return nil }

// Finish flushes then closes. Flushing must happen while the Flusher is
// still open; closing first would make Flush short-circuit with
// io.ErrClosedPipe and leave the buffer unflushed.
func Finish(f *Flusher) error {
	if err := f.Flush(); err != nil {
		return err
	}
	return f.Close()
}
