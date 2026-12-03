package exercise

import (
	"errors"
	"io"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestShortWrites(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := NewMeter(check.WriterFunc(func([]byte) (int, error) { return 2, io.ErrShortWrite }))
		check.Parallel(40, func(int) {
			n, err := m.Write([]byte("abc"))
			if n != 2 || !errors.Is(err, io.ErrShortWrite) {
				t.Error("应透传短写")
			}
			_, _ = m.Stats()
		})
		n, k := m.Stats()
		check.Equal(t, [2]int{n, k}, [2]int{80, 40})
	})
}
