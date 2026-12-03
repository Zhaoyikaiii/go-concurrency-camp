// Package check provides observations and controlled goroutines for the exercises.
// Call Pending inside a testing/synctest bubble.
package check

import (
	"reflect"
	"sync"
	"testing"
	"testing/synctest"
)

func Equal(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("得到 %#v，期望 %#v", got, want)
	}
}

func True(t *testing.T, ok bool, message string) {
	t.Helper()
	if !ok {
		t.Fatal(message)
	}
}

func Stream[T any](items ...T) chan T {
	ch := make(chan T, len(items))
	for _, v := range items {
		ch <- v
	}
	close(ch)
	return ch
}

func Collect[T any](in <-chan T) []T {
	items := []T{}
	for v := range in {
		items = append(items, v)
	}
	return items
}

func Async[T any](fn func() T) <-chan T {
	result := make(chan T, 1)
	go func() {
		result <- fn()
		close(result)
	}()
	return result
}

func Run(fn func()) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
	return done
}

func Pending[T any](t *testing.T, ch <-chan T) {
	t.Helper()
	synctest.Wait()
	select {
	case <-ch:
		t.Fatal("操作提前完成，应该仍在等待")
	default:
	}
}

func Parallel(n int, fn func(int)) {
	var tasks sync.WaitGroup
	for i := range n {
		tasks.Go(func() { fn(i) })
	}
	tasks.Wait()
}

// Log preserves the order in which callbacks recorded their events.
type Log[T any] struct {
	mu    sync.Mutex
	items []T
}

func (l *Log[T]) Add(v T) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.items = append(l.items, v)
}

func (l *Log[T]) Values() []T {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]T{}, l.items...)
}
