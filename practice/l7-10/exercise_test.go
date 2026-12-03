package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestPixelValuesAndOwnership(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first := []byte{0, 127, 255}
		frames := check.Stream(first, []byte{1})
		check.Equal(t, check.Collect(Invert(context.Background(), frames)), [][]byte{{255, 128, 0}, {254}})
		check.Equal(t, first, []byte{0, 127, 255})
	})
}

func TestCancelBlockedOutput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		in := make(chan []byte)
		out := Invert(ctx, in)
		in <- []byte{10}
		cancel()
		for range out {
		}
		close(in)
	})
}
