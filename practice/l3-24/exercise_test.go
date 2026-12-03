package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestThreeDepart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		live := make(chan string)
		check.Equal(t, LastPlayer([]<-chan string{check.Stream("move"), live, check.Stream[string](), check.Stream("stop")}), 1)
		check.Equal(t, LastPlayer([]<-chan string{live}), 0)
	})
}
