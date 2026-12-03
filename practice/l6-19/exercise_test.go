package exercise

import (
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestSearchWithInsert(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := NewListGate()
		entered, release := make(chan struct{}), make(chan struct{})
		a := check.Run(func() {
			g.Do("insert", func() {
				close(entered)
				<-release
			})
		})
		<-entered
		g.Do("search", func() { close(release) })
		<-a
	})
}

func TestDeletesAreExclusive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := NewListGate()
		var readers, writers atomic.Int32
		check.Parallel(80, func(i int) {
			kind := "delete"
			if i%3 != 0 {
				kind = "search"
			}
			g.Do(kind, func() {
				if kind == "delete" {
					if writers.Add(1) != 1 || readers.Load() != 0 {
						t.Error("删除未独占")
					}
					runtime.Gosched()
					writers.Add(-1)
				} else {
					readers.Add(1)
					if writers.Load() != 0 {
						t.Error("搜索与删除重叠")
					}
					runtime.Gosched()
					readers.Add(-1)
				}
			})
		})
	})
}
