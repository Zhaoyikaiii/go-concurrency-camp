package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestPerGroup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		slow := func(c context.Context) string {
			<-c.Done()
			return "slow"
		}
		got, err := Search(context.Background(), [][]Replica{{slow, func(context.Context) string { return "web" }}, {func(context.Context) string { return "image" }}})
		check.Equal(t, err, nil)
		check.Equal(t, got, []string{"web", "image"})
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err = Search(ctx, [][]Replica{{slow}})
		check.Equal(t, err, context.Canceled)
	})
}
