package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestOneInterruptDrains(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sig := make(chan struct{}, 2)
		drained := make(chan struct{})
		var history check.Log[string]
		done := check.Async(func() bool {
			return Interrupts(sig, drained, func() { history.Add("drain") }, func() { history.Add("force") })
		})
		sig <- struct{}{}
		synctest.Wait()
		before := history.Values()
		close(drained)
		check.Equal(t, <-done, false)
		check.Equal(t, before, []string{"drain"})
		check.Equal(t, history.Values(), before)
	})
}

func TestSecondInterruptEscalates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sig := check.Stream(struct{}{}, struct{}{})
		drained := make(chan struct{})
		var history check.Log[string]
		check.Equal(t, Interrupts(sig, drained, func() { history.Add("drain") }, func() { history.Add("force") }), true)
		check.Equal(t, history.Values(), []string{"drain", "force"})
	})
}
