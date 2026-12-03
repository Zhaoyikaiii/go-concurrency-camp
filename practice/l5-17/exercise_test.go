package exercise

import (
	"bytes"
	"io"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestUntilWriterCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rd, wr := io.Pipe()
		var dst bytes.Buffer
		done := CopyAsync(&dst, rd)
		_, err := wr.Write([]byte("ab"))
		check.Equal(t, err, nil)
		check.Pending(t, done)
		wr.Close()
		check.Equal(t, <-done, nil)
		check.Equal(t, dst.String(), "ab")
	})
}
