package exercise

import (
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestReadersCanOverlap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var r Room
		first, second := make(chan struct{}), make(chan struct{})
		a := check.Run(func() {
			r.Read(func() {
				close(first)
				<-second
			})
		})
		<-first
		r.Read(func() { close(second) })
		<-a
	})
}

func TestWriterExcludes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var r Room
		var inside atomic.Int32
		check.Parallel(30, func(i int) {
			if i%2 == 0 {
				r.Write(func() {
					if !inside.CompareAndSwap(0, -1) {
						t.Error("写者未独占")
						return
					}
					runtime.Gosched()
					inside.Store(0)
				})
			} else {
				r.Read(func() {
					if inside.Add(1) <= 0 {
						t.Error("读写重叠")
					}
					runtime.Gosched()
					inside.Add(-1)
				})
			}
		})
	})
}
