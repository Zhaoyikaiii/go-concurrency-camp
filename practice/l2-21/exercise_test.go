package exercise

import (
	"fmt"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestRolesAndOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, n := range []int{0, 1, 4, 5} {
			var log check.Log[string]
			ZeroOddEven(n, func(s string, i int) { log.Add(fmt.Sprintf("%s%d", s, i)) })
			want := []string{}
			for i := 1; i <= n; i++ {
				s := "odd"
				if i%2 == 0 {
					s = "even"
				}
				want = append(want, "zero0", fmt.Sprintf("%s%d", s, i))
			}
			check.Equal(t, log.Values(), want)
		}
	})
}
