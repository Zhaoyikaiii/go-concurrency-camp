package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCapacityOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := NewBounded(1)
		q.Put(10)
		put := check.Run(func() { q.Put(20) })
		check.Pending(t, put)
		check.Equal(t, q.Get(), 10)
		<-put
		check.Equal(t, q.Get(), 20)
		read := check.Async(q.Get)
		check.Pending(t, read)
		q.Put(30)
		check.Equal(t, <-read, 30)
	})
}
