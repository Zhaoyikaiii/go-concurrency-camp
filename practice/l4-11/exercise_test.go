package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestHitMissCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, tc := range []struct {
			key  int
			want bool
		}{{7, true}, {9, false}} {
			v, e := Find(context.Background(), []int{1, 2, 3, 7, 7}, tc.key, 3)
			check.Equal(t, e, nil)
			check.Equal(t, v, tc.want)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, e := Find(ctx, []int{5}, 5, 1)
		check.Equal(t, e, context.Canceled)
	})
}
