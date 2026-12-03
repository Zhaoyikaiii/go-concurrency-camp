package exercise

import (
	"context"
	"strings"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestBetweenReads(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		src := strings.NewReader("ab")
		r := Reader(ctx, src)
		b := make([]byte, 1)
		n, e := r.Read(b)
		check.Equal(t, n, 1)
		check.Equal(t, e, nil)
		check.Equal(t, string(b), "a")
		cancel()
		n, e = r.Read(b)
		check.Equal(t, n, 0)
		check.Equal(t, e, context.Canceled)
		check.Equal(t, src.Len(), 1)
	})
}
