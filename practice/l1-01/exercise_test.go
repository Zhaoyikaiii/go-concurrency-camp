package exercise

import (
	"fmt"
	"slices"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestTwoSequences(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var up, down check.Log[int]
		upStarted, downStarted := make(chan struct{}), make(chan struct{})
		finished := check.Run(func() {
			CountBoth(3, func(side string, n int) {
				switch side {
				case "up":
					if n == 0 {
						close(upStarted)
						<-downStarted
					}
					up.Add(n)
				case "down":
					if n == 3 {
						close(downStarted)
						<-upStarted
					}
					down.Add(n)
				}
			})
		})
		<-finished
		check.Equal(t, up.Values(), []int{0, 1, 2, 3})
		check.Equal(t, down.Values(), []int{3, 2, 1, 0})
	})
}

func TestZero(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var log check.Log[string]
		CountBoth(0, func(side string, n int) { log.Add(fmt.Sprintf("%s=%d", side, n)) })
		got := log.Values()
		slices.Sort(got)
		check.Equal(t, got, []string{"down=0", "up=0"})
	})
}
