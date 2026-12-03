package exercise

import (
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestOneGroupAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := NewPassage(3)
		var active [2]atomic.Int32
		check.Parallel(80, func(i int) {
			g := i % 2
			p.Use(g, func() {
				if active[g].Add(1) > 3 || active[1-g].Load() > 0 {
					t.Error("容量或组别冲突")
				}
				runtime.Gosched()
				active[g].Add(-1)
			})
		})
	})
}

func TestAllowSameGroup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := NewPassage(3)
		entered, release := make(chan struct{}), make(chan struct{})
		a := check.Run(func() {
			p.Use(0, func() {
				close(entered)
				<-release
			})
		})
		<-entered
		p.Use(0, func() { close(release) })
		<-a
	})
}
