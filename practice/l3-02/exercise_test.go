package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestKeepPositions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gate := make(chan struct{})
		var calls atomic.Int32
		got := FetchAll([]string{"A", "B", "A"}, func(id string) string {
			calls.Add(1)
			if id == "B" {
				close(gate)
			} else {
				<-gate
			}
			return id + "!"
		})
		check.Equal(t, got, []string{"A!", "B!", "A!"})
		check.Equal(t, calls.Load(), int32(3))
	})
}
