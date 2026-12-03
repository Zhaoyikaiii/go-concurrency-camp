package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestIndependentRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		root := context.Background()
		a, b := WithID(root, "a"), WithID(root, "b")
		check.Parallel(20, func(i int) {
			if ID(a) != "a" || ID(b) != "b" {
				t.Error("标识串到了另一份请求")
			}
		})
		check.Equal(t, ID(root), "")
		check.Equal(t, ID(context.WithValue(root, "id", "other")), "")
	})
}
