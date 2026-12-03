package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCountWhileWriting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var r Registry
		check.Parallel(200, func(i int) {
			r.Put(i % 50)
			_ = r.Len()
		})
		check.Equal(t, r.Len(), 50)
	})
}
