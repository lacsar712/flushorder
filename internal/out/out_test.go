package out_test

import (
	"testing"
	"example.com/flushorder/internal/out"
)

func TestFinish(t *testing.T) {
	f := &out.Flusher{}
	_, _ = f.Write([]byte("hi"))
	if err := out.Finish(f); err != nil {
		t.Fatal(err)
	}
}
