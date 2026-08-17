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

// Finish flushes then closes.
func Finish(f *Flusher) error {
	if err := f.Flush(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
