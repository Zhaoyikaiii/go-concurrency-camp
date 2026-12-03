package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestIndependentClocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		slow := make(chan string)
		out := Wall(map[string]<-chan string{"A": slow, "B": check.Stream("08", "09")})
		check.Equal(t, <-out, Tick{"B", "08"})
		check.Equal(t, <-out, Tick{"B", "09"})
		slow <- "12"
		close(slow)
		check.Equal(t, check.Collect(out), []Tick{{"A", "12"}})
	})
}
