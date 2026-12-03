package exercise

import (
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestForkOwnership(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		table := NewTable()
		var forks [5]atomic.Int32
		check.Parallel(5, func(i int) {
			for range 12 {
				table.Eat(i, func() {
					a, b := i, (i+1)%5
					left, right := forks[a].Add(1), forks[b].Add(1)
					if left != 1 || right != 1 {
						t.Error("叉子被重复持有")
					}
					runtime.Gosched()
					forks[a].Add(-1)
					forks[b].Add(-1)
				})
			}
		})
	})
}

func TestDisjointDiners(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		table := NewTable()
		entered, release := make(chan struct{}), make(chan struct{})
		a := check.Run(func() {
			table.Eat(0, func() {
				close(entered)
				<-release
			})
		})
		<-entered
		table.Eat(2, func() { close(release) })
		<-a
	})
}
